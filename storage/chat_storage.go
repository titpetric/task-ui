package storage

import (
	"context"

	"github.com/titpetric/task-ui/app/model"
)

// ChatStorage keeps the participants of a chat thread and how far each has read.
type ChatStorage struct {
	db DB
}

// NewChatStorage returns the storage over a pool.
func NewChatStorage(db DB) *ChatStorage {
	return &ChatStorage{db: db}
}

// CreateRoot inserts a chat root and both participants atomically.
func (s *ChatStorage) CreateRoot(ctx context.Context, note *model.Note, participants []Participant) error {
	return inTx(ctx, s.db, func(c conn) error {
		if err := insertNote(ctx, c, note, false); err != nil {
			return err
		}
		for _, participant := range participants {
			row := &model.NoteParticipant{NoteID: note.ID, UserID: participant.UserID, UserName: participant.UserName, LastReadAt: participant.LastReadAt, CreatedAt: stamp()}
			if err := c.Exec(ctx, "INSERT INTO thread_participant (thread_id, user_id, user_name, last_read_at, created_at) VALUES (?, ?, ?, ?, ?)",
				row.NoteID, row.UserID, row.UserName, row.LastReadAt, row.CreatedAt); err != nil {
				return err
			}
		}
		return nil
	})
}

// Reply inserts a chat reply and moves its author's read marker atomically.
func (s *ChatStorage) Reply(ctx context.Context, note *model.Note, userID string) error {
	return inTx(ctx, s.db, func(c conn) error {
		if err := insertNote(ctx, c, note, false); err != nil {
			return err
		}
		return c.Exec(ctx, "UPDATE thread_participant SET last_read_at = ? WHERE thread_id = ? AND user_id = ?", stamp(), note.ParentID, userID)
	})
}

// Root returns a live chat root by ID, or ErrNotFound.
func (s *ChatStorage) Root(ctx context.Context, id string) (*model.Note, error) {
	note, err := client(s.db).Get[model.Note](ctx, "SELECT "+noteColumns+noteFrom+
		" WHERE c.id = ? AND c.id = t.id AND t.kind = ? AND "+Live, id, "chat")
	return note, notFound(err)
}

// Messages returns a chat thread's root and replies in the order they were sent.
func (s *ChatStorage) Messages(ctx context.Context, id string) ([]model.Note, error) {
	return client(s.db).Select[model.Note](ctx, "SELECT "+noteColumns+noteFrom+" WHERE c.thread_id = ? AND "+Live+" ORDER BY c.rowid", id)
}

// IsParticipant reports whether a user may read and post in a chat thread.
func (s *ChatStorage) IsParticipant(ctx context.Context, noteID, userID string) (bool, error) {
	rows, err := client(s.db).Select[model.NoteParticipant](ctx, "SELECT thread_id AS note_id, user_id, user_name, last_read_at, created_at FROM thread_participant WHERE thread_id = ? AND user_id = ?", noteID, userID)
	if err != nil {
		return false, err
	}
	return len(rows) > 0, nil
}

// Peer returns the other participant's name, or the first participant when the reader is not one.
func (s *ChatStorage) Peer(ctx context.Context, noteID, userID string) (string, error) {
	rows, err := client(s.db).Select[model.NoteParticipant](ctx, "SELECT thread_id AS note_id, user_id, user_name, last_read_at, created_at FROM thread_participant WHERE thread_id = ? ORDER BY created_at, user_id", noteID)
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if row.UserID != userID {
			return row.UserName, nil
		}
	}
	return "", nil
}

// Audio returns the live chat message an ID names, or ErrNotFound.
func (s *ChatStorage) Audio(ctx context.Context, id string) (*model.Note, error) {
	note, err := client(s.db).Get[model.Note](ctx, "SELECT "+noteColumns+noteFrom+
		" WHERE c.id = ? AND t.kind = ? AND "+Live, id, "chat")
	return note, notFound(err)
}

// ByAudio returns the live chat message whose audio path is path, or ErrNotFound.
func (s *ChatStorage) ByAudio(ctx context.Context, path string) (*model.Note, error) {
	note, err := client(s.db).Get[model.Note](ctx, "SELECT "+noteColumns+noteFrom+
		" WHERE c.audio_path = ? AND t.kind = ? AND "+Live+" ORDER BY c.rowid LIMIT 1", path, "chat")
	return note, notFound(err)
}

// MarkRead moves a participant's read marker to now.
func (s *ChatStorage) MarkRead(ctx context.Context, noteID, userID string) error {
	return client(s.db).Exec(ctx, "UPDATE thread_participant SET last_read_at = ? WHERE thread_id = ? AND user_id = ?", stamp(), noteID, userID)
}

// Unread counts a participant's unread messages in a chat thread.
func (s *ChatStorage) Unread(ctx context.Context, noteID, userID string) (int64, error) {
	count, err := client(s.db).Get[int64](ctx, `SELECT COUNT(*) FROM comment c
		JOIN thread t ON t.id = c.thread_id
		LEFT JOIN thread_participant p ON p.thread_id = ? AND p.user_id = ?
		WHERE c.thread_id = ? AND t.deleted_at IS NULL AND c.user_id <> ?
		AND (p.last_read_at IS NULL OR c.created_at > p.last_read_at)`, noteID, userID, noteID, userID)
	if err != nil {
		return 0, err
	}
	return *count, nil
}

// List returns the chat threads a user participates in, newest message first.
func (s *ChatStorage) List(ctx context.Context, userID string, limit int) ([]ChatSummary, error) {
	if limit <= 0 {
		limit = 50
	}
	return client(s.db).Select[ChatSummary](ctx, `SELECT p.thread_id AS id, p.last_read_at AS last_read_at,
		m.id AS last_id, m.user_id AS last_user_id, m.user_name AS last_user_name,
		m.body AS last_body, m.spoken AS last_spoken, m.audio_path AS last_audio_path, m.created_at AS last_at,
		COALESCE((SELECT q.user_name FROM thread_participant q
			WHERE q.thread_id = p.thread_id AND q.user_id <> p.user_id
			ORDER BY q.created_at, q.user_id LIMIT 1), '') AS peer,
		(SELECT COUNT(*) FROM comment u
			WHERE u.thread_id = p.thread_id AND u.user_id <> p.user_id
			AND (p.last_read_at IS NULL OR u.created_at > p.last_read_at)) AS unread
		FROM thread_participant p
		JOIN thread t ON t.id = p.thread_id AND t.kind = 'chat' AND t.deleted_at IS NULL
		JOIN comment m ON m.rowid = (SELECT MAX(rowid) FROM comment WHERE thread_id = p.thread_id)
		WHERE p.user_id = ?
		ORDER BY m.rowid DESC LIMIT ?`, userID, limit)
}
