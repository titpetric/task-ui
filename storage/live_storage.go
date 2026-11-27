package storage

import (
	"context"

	"github.com/titpetric/task-ui/app/model"
)

// LiveStorage keeps a prompt thread's Claude session and the turns queued for it.
type LiveStorage struct {
	db DB
}

// NewLiveStorage returns the storage over a pool.
func NewLiveStorage(db DB) *LiveStorage {
	return &LiveStorage{db: db}
}

// Session returns the live session of a thread, or ErrNotFound.
func (s *LiveStorage) Session(ctx context.Context, threadID string) (*model.LiveSession, error) {
	row, err := client(s.db).Get[model.LiveSession](ctx, "SELECT * FROM live_session WHERE thread_id = ?", threadID)
	return row, notFound(err)
}

// Put writes a live session, replacing the row of its thread.
func (s *LiveStorage) Put(ctx context.Context, live *model.LiveSession) error {
	if live.ThreadID == "" {
		return ErrNotFound
	}
	now := stamp()
	if live.CreatedAt == nil {
		live.CreatedAt = now
	}
	live.UpdatedAt = now
	return client(s.db).Exec(ctx,
		"INSERT INTO live_session (thread_id, user_id, user_name, claude_session, dir, workspace_id, state, error, started_at, last_turn_at, idle_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(thread_id) DO UPDATE SET user_id = excluded.user_id, user_name = excluded.user_name, claude_session = excluded.claude_session, dir = excluded.dir, workspace_id = excluded.workspace_id, state = excluded.state, error = excluded.error, started_at = excluded.started_at, last_turn_at = excluded.last_turn_at, idle_at = excluded.idle_at, updated_at = excluded.updated_at",
		live.ThreadID, live.UserID, live.UserName, live.ClaudeSession, live.Dir, live.WorkspaceID, live.State, live.Error, utc(live.StartedAt), utc(live.LastTurnAt), utc(live.IdleAt), utc(live.CreatedAt), utc(live.UpdatedAt))
}

// SetState writes a live session's state and the error that explains it.
func (s *LiveStorage) SetState(ctx context.Context, threadID, state, reason string) error {
	return client(s.db).Exec(ctx, "UPDATE live_session SET state = ?, error = ?, updated_at = ? WHERE thread_id = ?", state, reason, stamp(), threadID)
}

// Touch marks a thread's last turn, keeping the session active.
func (s *LiveStorage) Touch(ctx context.Context, threadID string) error {
	return client(s.db).Exec(ctx, "UPDATE live_session SET state = 'active', last_turn_at = ?, updated_at = ? WHERE thread_id = ?", stamp(), stamp(), threadID)
}

// Idle marks a live session stopped and ready to resume.
func (s *LiveStorage) Idle(ctx context.Context, threadID string) error {
	return client(s.db).Exec(ctx, "UPDATE live_session SET state = 'idle', idle_at = ?, updated_at = ? WHERE thread_id = ?", stamp(), stamp(), threadID)
}

// Delete removes a thread's live session.
func (s *LiveStorage) Delete(ctx context.Context, threadID string) error {
	return client(s.db).Exec(ctx, "DELETE FROM live_session WHERE thread_id = ?", threadID)
}

// SessionIDs returns the Claude sessions a live thread owns, idle or active.
func (s *LiveStorage) SessionIDs(ctx context.Context) ([]string, error) {
	return client(s.db).Select[string](ctx, "SELECT claude_session FROM live_session WHERE claude_session != ''")
}

// Enqueue writes a turn to send when the process is free.
func (s *LiveStorage) Enqueue(ctx context.Context, turn *model.LiveTurn) error {
	if turn.ID == "" {
		turn.ID = model.NewID()
	}
	if turn.State == "" {
		turn.State = "queued"
	}
	if turn.CreatedAt == nil {
		turn.CreatedAt = stamp()
	}
	return client(s.db).Exec(ctx,
		"INSERT INTO live_turn (id, thread_id, question_id, answer_id, user_id, user_name, state, claude_uuid, error, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		turn.ID, turn.ThreadID, turn.QuestionID, turn.AnswerID, turn.UserID, turn.UserName, turn.State, turn.ClaudeUUID, turn.Error, utc(turn.CreatedAt))
}

// NextQueued returns the oldest queued turn of a thread, or ErrNotFound.
func (s *LiveStorage) NextQueued(ctx context.Context, threadID string) (*model.LiveTurn, error) {
	row, err := client(s.db).Get[model.LiveTurn](ctx, "SELECT * FROM live_turn WHERE thread_id = ? AND state = 'queued' ORDER BY rowid LIMIT 1", threadID)
	return row, notFound(err)
}

// Turn marks a turn sent.
func (s *LiveStorage) Turn(ctx context.Context, id string) error {
	return client(s.db).Exec(ctx, "UPDATE live_turn SET state = 'sent', sent_at = ? WHERE id = ?", stamp(), id)
}

// Answered marks a turn answered, with the UUID the result names when it has one.
func (s *LiveStorage) Answered(ctx context.Context, id, claudeUUID, reason string) error {
	return client(s.db).Exec(ctx, "UPDATE live_turn SET state = 'answered', claude_uuid = ?, error = ?, answered_at = ? WHERE id = ?", claudeUUID, reason, stamp(), id)
}

// Failed marks a turn failed with the reason.
func (s *LiveStorage) Failed(ctx context.Context, id, reason string) error {
	return client(s.db).Exec(ctx, "UPDATE live_turn SET state = 'failed', error = ?, answered_at = ? WHERE id = ?", reason, stamp(), id)
}

// Stopped marks every turn of a thread that never answered stopped.
func (s *LiveStorage) Stopped(ctx context.Context, threadID string) error {
	return client(s.db).Exec(ctx, "UPDATE live_turn SET state = 'stopped', answered_at = ? WHERE thread_id = ? AND state IN ('queued', 'sent')", stamp(), threadID)
}

// FailSent fails the turns of a thread the process took but did not answer.
func (s *LiveStorage) FailSent(ctx context.Context, threadID, reason string) error {
	return client(s.db).Exec(ctx, "UPDATE live_turn SET state = 'failed', error = ?, answered_at = ? WHERE thread_id = ? AND state = 'sent'", reason, stamp(), threadID)
}

// Turns returns a thread's turns in the order they were queued.
func (s *LiveStorage) Turns(ctx context.Context, threadID string) ([]model.LiveTurn, error) {
	return client(s.db).Select[model.LiveTurn](ctx, "SELECT * FROM live_turn WHERE thread_id = ? ORDER BY rowid", threadID)
}

// DeleteTurns removes every turn of a thread.
func (s *LiveStorage) DeleteTurns(ctx context.Context, threadID string) error {
	return client(s.db).Exec(ctx, "DELETE FROM live_turn WHERE thread_id = ?", threadID)
}
