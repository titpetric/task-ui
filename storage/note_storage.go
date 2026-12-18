package storage

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
)

// NoteStorage reads and writes thread and comment: a note is a thread's
// opening comment, or a reply.
type NoteStorage struct {
	db DB
}

// NewNoteStorage returns the storage over a pool.
func NewNoteStorage(db DB) *NoteStorage {
	return &NoteStorage{db: db}
}

// NoteFilter narrows a listing. Zero values match everything; Mention
// matches the threads whose note or a reply names the user, and State
// the notes in the state.
type NoteFilter struct {
	Channel string
	Mention string
	State   string
	// Prompts lists the prompt threads, the notes with a workspace;
	// false lists the board's notes, which have none.
	Prompts bool
	// WorkspaceID, ProjectID and Dir narrow the threads to a workspace, a
	// project and the place they ran, as Note.Dir holds it.
	WorkspaceID string
	ProjectID   string
	Dir         string
	// AboutRunID narrows the prompts to the threads about a run; without
	// it, a filter by Dir leaves those out, as the run's page lists them.
	AboutRunID string
	// AboutRunIDs narrows the prompts to the threads about any of the
	// runs, as the Files list looks up the summaries of the last runs.
	AboutRunIDs []string
	// AboutWorkflowRunID narrows the prompts to the thread of a workflow
	// run's prompt; a filter by Dir leaves those out, as the workflow
	// run's page lists them.
	AboutWorkflowRunID string
	// Area narrows the prompts to those of an area's page, such as
	// model.AreaWorkflows; a filter by Dir leaves those out.
	Area string
	// UserName narrows to the threads a user started.
	UserName string
	// Query narrows to threads whose opening comment holds it.
	Query string
	// Limit keeps the newest; zero keeps them all.
	Limit int
	// Threads lists every thread, the board's and the prompts alike, and
	// ignores Prompts and what narrows a prompt.
	Threads bool
}

// Live is the WHERE clause a listing adds: a deleted thread reads its comments by nothing.
const Live = "t.deleted_at IS NULL"

// noteColumns reads a thread's view of one comment, the opening comment when c.id is t.id.
const noteColumns = `c.id AS id,
	CASE WHEN t.kind = 'chat' THEN 'chat' ELSE 'notes' END AS channel,
	CASE WHEN c.id = t.id THEN '' ELSE c.thread_id END AS parent_id,
	c.user_id AS user_id,
	c.user_name AS user_name,
	c.body AS body,
	c.mentions AS mentions,
	CASE WHEN c.id = t.id THEN t.state ELSE c.state END AS state,
	CASE WHEN c.id = t.id THEN t.run_id ELSE c.run_id END AS run_id,
	c.created_at AS created_at,
	t.updated_at AS updated_at,
	t.about_run_id AS about_run_id,
	t.about_workflow_run_id AS about_workflow_run_id,
	CASE WHEN c.id = t.id THEN t.agent ELSE c.agent END AS agent,
	t.area AS area,
	c.edited_at AS edited_at,
	t.fork_of AS fork_of,
	t.origin AS origin,
	t.deleted_at AS deleted_at,
	c.audio_path AS audio_path,
	c.spoken AS spoken,
	t.workspace_id AS workspace_id,
	t.project_id AS project_id,
	t.folder AS dir`

// noteFrom joins the comment to its thread, for noteColumns.
const noteFrom = " FROM comment c JOIN thread t ON t.id = c.thread_id"

// Create inserts a note, with the mentions of its body.
func (s *NoteStorage) Create(ctx context.Context, note *model.Note) error {
	return inTx(ctx, s.db, func(c conn) error {
		return insertNote(ctx, c, note, false)
	})
}

// CreateAnswer inserts the reply a run fills when it ends, which starts empty.
func (s *NoteStorage) CreateAnswer(ctx context.Context, note *model.Note) error {
	return insertNote(ctx, client(s.db), note, true)
}

// insertNote writes the thread of a root note and the comment of any note.
func insertNote(ctx context.Context, c conn, note *model.Note, empty bool) error {
	note.Body = strings.TrimSpace(note.Body)
	if note.UserName == "" || (note.Body == "" && !empty) {
		return errors.New("a note needs an author and some text")
	}
	if note.Channel == "" {
		note.Channel = model.ChannelNotes
	}
	if note.ID == "" {
		note.ID = model.NewID()
	}
	note.Mentions = model.EncodeMentions(model.Mentions(note.Body))
	note.CreatedAt = stamp()
	note.UpdatedAt = note.CreatedAt

	if note.ParentID == "" {
		thread := &model.Thread{
			ID: note.ID, WorkspaceID: note.WorkspaceID, ProjectID: note.ProjectID, Folder: note.Dir, Kind: noteKind(note),
			Title: noteTitle(note.Body), UserID: note.UserID, UserName: note.UserName,
			Agent: note.Agent, State: note.State, RunID: note.RunID, AboutRunID: note.AboutRunID,
			AboutWorkflowRunID: note.AboutWorkflowRunID, Origin: note.Origin, Area: note.Area,
			ForkOf: note.ForkOf, DeletedAt: note.DeletedAt, CreatedAt: note.CreatedAt, UpdatedAt: note.UpdatedAt,
		}
		if err := c.Insert(ctx, model.ThreadTable, thread); err != nil {
			return err
		}
	}
	comment := &model.Comment{
		ID: note.ID, ThreadID: note.ID, UserID: note.UserID, UserName: note.UserName,
		Body: note.Body, Mentions: note.Mentions, Spoken: note.Spoken, AudioPath: note.AudioPath,
		Agent: note.Agent, EditedAt: note.EditedAt, CreatedAt: note.CreatedAt,
	}
	if note.ParentID != "" {
		comment.ThreadID, comment.State, comment.RunID = note.ParentID, note.State, note.RunID
	}
	return c.Insert(ctx, model.CommentTable, comment)
}

// noteKind names a thread's meaning from the note's channel and what it asks about.
func noteKind(note *model.Note) string {
	switch {
	case note.Channel == model.ChannelChat:
		return "chat"
	case note.AboutWorkflowRunID != "":
		return "workflow"
	case note.AboutRunID != "":
		return "run"
	case note.WorkspaceID != "":
		return "prompt"
	}
	return "note"
}

// noteTitle is the first line of a body, cut short, as a thread names itself.
func noteTitle(body string) string {
	line := body
	if at := strings.IndexByte(line, '\n'); at >= 0 {
		line = line[:at]
	}
	line = strings.TrimSpace(line)
	if len(line) > 80 {
		line = strings.TrimSpace(line[:80])
	}
	return line
}

// Get returns a note by ID, or ErrNotFound once its thread is deleted.
func (s *NoteStorage) Get(ctx context.Context, id string) (*model.Note, error) {
	note, err := client(s.db).Get[model.Note](ctx, "SELECT "+noteColumns+noteFrom+" WHERE c.id = ? AND "+Live, id)
	return note, notFound(err)
}

// ByRun returns the thread a run answered, by the thread or a reply it names, or ErrNotFound.
func (s *NoteStorage) ByRun(ctx context.Context, runID string) (*model.Note, error) {
	if runID == "" {
		return nil, ErrNotFound
	}
	note, err := client(s.db).Get[model.Note](ctx, "SELECT "+noteColumns+noteFrom+
		" WHERE c.id = t.id AND (t.run_id = ? OR EXISTS (SELECT 1 FROM comment r WHERE r.thread_id = t.id AND r.run_id = ?)) AND "+Live+" ORDER BY t.rowid LIMIT 1", runID, runID)
	if err != nil {
		return nil, notFound(err)
	}
	return note, nil
}

// List returns the notes that start a thread, newest first.
func (s *NoteStorage) List(ctx context.Context, filter NoteFilter) ([]model.Note, error) {
	where := []string{"c.id = t.id", Live}
	var args []any
	if filter.Channel != "" {
		if filter.Channel == model.ChannelChat {
			where = append(where, "t.kind = ?")
		} else {
			where = append(where, "t.kind <> ?")
		}
		args = append(args, model.ChannelChat)
	}
	if filter.Mention != "" {
		where = append(where, "(c.mentions LIKE ? OR EXISTS (SELECT 1 FROM comment r WHERE r.thread_id = t.id AND r.id <> c.id AND r.mentions LIKE ?))")
		args = append(args, "% "+filter.Mention+" %", "% "+filter.Mention+" %")
	}
	if filter.State != "" {
		where = append(where, "t.state = ?")
		args = append(args, filter.State)
	}
	if filter.UserName != "" {
		where = append(where, "t.user_name = ?")
		args = append(args, filter.UserName)
	}
	if filter.ProjectID != "" {
		where = append(where, "t.project_id = ?")
		args = append(args, filter.ProjectID)
	}
	if filter.Query != "" {
		where = append(where, "c.body LIKE ?")
		args = append(args, "%"+filter.Query+"%")
	}
	switch {
	case filter.Threads:
		if filter.WorkspaceID != "" {
			where = append(where, "t.workspace_id = ?")
			args = append(args, filter.WorkspaceID)
		}
		if filter.Dir != "" {
			where = append(where, "t.folder = ?")
			args = append(args, filter.Dir)
		}
	case !filter.Prompts:
		if filter.WorkspaceID != "" {
			where = append(where, "t.workspace_id = ?")
			args = append(args, filter.WorkspaceID)
		} else {
			where = append(where, "t.workspace_id = ''")
		}
		if filter.Dir != "" {
			where = append(where, "t.folder = ?")
			args = append(args, filter.Dir)
		}
	default:
		where = append(where, "t.workspace_id <> ''")
		if filter.WorkspaceID != "" {
			where = append(where, "t.workspace_id = ?")
			args = append(args, filter.WorkspaceID)
		}
		if filter.Dir != "" {
			where = append(where, "t.folder = ?")
			args = append(args, filter.Dir)
		}
		if filter.AboutRunID != "" || filter.Dir != "" {
			where = append(where, "t.about_run_id = ?")
			args = append(args, filter.AboutRunID)
		}
		if len(filter.AboutRunIDs) > 0 {
			where = append(where, "t.about_run_id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(filter.AboutRunIDs)), ",")+")")
			for _, id := range filter.AboutRunIDs {
				args = append(args, id)
			}
		}
		if filter.AboutWorkflowRunID != "" || filter.Dir != "" {
			where = append(where, "t.about_workflow_run_id = ?")
			args = append(args, filter.AboutWorkflowRunID)
		}
		if filter.Area != "" || filter.Dir != "" {
			where = append(where, "t.area = ?")
			args = append(args, filter.Area)
		}
	}
	query := "SELECT " + noteColumns + noteFrom + " WHERE " + strings.Join(where, " AND ") + " ORDER BY t.rowid DESC"
	if filter.Limit > 0 {
		query += " LIMIT " + strconv.Itoa(filter.Limit)
	}
	return client(s.db).Select[model.Note](ctx, query, args...)
}

// Feed returns the prompt and board threads that start a conversation, newest activity first.
func (s *NoteStorage) Feed(ctx context.Context, filter ConversationFilter) ([]Conversation, error) {
	where := []string{"c.id = t.id", Live, "t.kind <> ?"}
	args := []any{model.ChannelChat}
	if filter.WorkspaceID != "" {
		where = append(where, "t.workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ProjectID != "" {
		where = append(where, "t.project_id = ?")
		args = append(args, filter.ProjectID)
	}
	if filter.Folder != "" {
		where = append(where, "(t.folder = ? OR t.folder LIKE ?)")
		args = append(args, filter.Folder, filter.Folder+"/%")
	}
	if filter.UserName != "" {
		where = append(where, "t.user_name = ?")
		args = append(args, filter.UserName)
	}
	if filter.State != "" {
		where = append(where, "t.state = ?")
		args = append(args, filter.State)
	} else if filter.Live {
		where = append(where, "(t.state IN (?, ?) OR (t.state IN (?, ?) AND t.updated_at >= ?))")
		args = append(args, model.NoteOpen, model.NoteWorking, model.NoteDone, model.NoteFailed, stamp().Add(-time.Hour))
	}
	if filter.Query != "" {
		where = append(where, "c.body LIKE ?")
		args = append(args, "%"+filter.Query+"%")
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := "SELECT " + noteColumns + ", COALESCE((SELECT MAX(r.created_at) FROM comment r WHERE r.thread_id = t.id AND r.id <> t.id), t.created_at) AS last_at, " +
		"(SELECT COUNT(*) FROM comment r WHERE r.thread_id = t.id AND r.id <> t.id) AS messages" + noteFrom +
		" WHERE " + strings.Join(where, " AND ") +
		" ORDER BY last_at DESC, t.id DESC LIMIT " + strconv.Itoa(limit)
	return client(s.db).Select[Conversation](ctx, query, args...)
}

// Replies returns the replies to the notes, oldest first, by note.
func (s *NoteStorage) Replies(ctx context.Context, ids []string) (map[string][]model.Note, error) {
	replies := map[string][]model.Note{}
	if len(ids) == 0 {
		return replies, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := client(s.db).Select[model.Note](ctx, "SELECT "+noteColumns+noteFrom+
		" WHERE c.thread_id IN ("+marks+") AND c.id <> c.thread_id AND "+Live+" ORDER BY c.rowid", args...)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		replies[row.ParentID] = append(replies[row.ParentID], row)
	}
	return replies, nil
}

// SetState records how the agent's work on a note goes, and the run.
func (s *NoteStorage) SetState(ctx context.Context, id, state, runID string) error {
	now := stamp()
	return inTx(ctx, s.db, func(c conn) error {
		if err := c.Exec(ctx, "UPDATE thread SET state = ?, run_id = CASE WHEN ? = '' THEN run_id ELSE ? END, updated_at = ? WHERE id = ?", state, runID, runID, now, id); err != nil {
			return err
		}
		threads := c.RowsAffected()
		if err := c.Exec(ctx, "UPDATE comment SET state = ?, run_id = CASE WHEN ? = '' THEN run_id ELSE ? END, edited_at = ? WHERE id = ?", state, runID, runID, now, id); err != nil {
			return err
		}
		if threads == 0 && c.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// SetAgent sets the agent a thread's runs answer as, ErrNotFound off a reply.
func (s *NoteStorage) SetAgent(ctx context.Context, id, agent string) error {
	return s.change(ctx, "UPDATE thread SET agent = ?, updated_at = ? WHERE id = ?", agent, stamp(), id)
}

// Remove deletes one empty reply, the placeholder of a run that answered elsewhere.
func (s *NoteStorage) Remove(ctx context.Context, id string) error {
	return s.change(ctx, "DELETE FROM comment WHERE id = ? AND id <> thread_id AND TRIM(body) = ''", id)
}

// Release sets a note's state and lets go of its run, for someone who works on it over MCP.
func (s *NoteStorage) Release(ctx context.Context, id, state string) error {
	now := stamp()
	return inTx(ctx, s.db, func(c conn) error {
		if err := c.Exec(ctx, "UPDATE thread SET state = ?, run_id = '', updated_at = ? WHERE id = ?", state, now, id); err != nil {
			return err
		}
		threads := c.RowsAffected()
		if err := c.Exec(ctx, "UPDATE comment SET state = ?, run_id = '', edited_at = ? WHERE id = ?", state, now, id); err != nil {
			return err
		}
		if threads == 0 && c.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// Answer replaces the agent's answer in its reply, with the run it comes from and the state it holds.
func (s *NoteStorage) Answer(ctx context.Context, id, body, state, runID string) error {
	body = strings.TrimSpace(body)
	if body == "" {
		return errors.New("a note needs some text")
	}
	return s.change(ctx, "UPDATE comment SET body = ?, mentions = ?, state = ?, run_id = CASE WHEN ? = '' THEN run_id ELSE ? END WHERE id = ?",
		body, model.EncodeMentions(model.Mentions(body)), state, runID, runID, id)
}

// change runs an update of one note, ErrNotFound when there is none.
func (s *NoteStorage) change(ctx context.Context, query string, args ...any) error {
	db := client(s.db)
	if err := db.Exec(ctx, query, args...); err != nil {
		return err
	}
	if db.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Restart drops a reply and every comment after it in its thread, with their events, and answers how many comments it removed.
func (s *NoteStorage) Restart(ctx context.Context, threadID, replyID string) (int64, error) {
	var removed int64
	err := inTx(ctx, s.db, func(c conn) error {
		if err := c.Exec(ctx, `DELETE FROM comment_event WHERE comment_id IN (
			SELECT id FROM comment WHERE thread_id = ? AND rowid >= (SELECT rowid FROM comment WHERE id = ? AND thread_id = ?))`,
			threadID, replyID, threadID); err != nil {
			return err
		}
		if err := c.Exec(ctx, `DELETE FROM comment WHERE thread_id = ? AND id <> ? AND rowid >= (SELECT rowid FROM comment WHERE id = ? AND thread_id = ?)`,
			threadID, threadID, replyID, threadID); err != nil {
			return err
		}
		removed = c.RowsAffected()
		return nil
	})
	return removed, err
}

// Delete marks a thread deleted, out of every listing, or removes one reply.
func (s *NoteStorage) Delete(ctx context.Context, id string) error {
	now := stamp()
	return inTx(ctx, s.db, func(c conn) error {
		if err := c.Exec(ctx, "UPDATE thread SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL", now, now, id); err != nil {
			return err
		}
		if c.RowsAffected() > 0 {
			return nil
		}
		if err := c.Exec(ctx, "DELETE FROM comment WHERE id = ? AND id <> thread_id", id); err != nil {
			return err
		}
		if c.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}
