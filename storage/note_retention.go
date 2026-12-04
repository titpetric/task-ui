package storage

import (
	"context"
	"sort"
	"time"

	"github.com/titpetric/task-ui/app/model"
)

// Purge removes a thread, its comments and their events, for retention.
func (s *NoteStorage) Purge(ctx context.Context, id string) error {
	return inTx(ctx, s.db, func(c conn) error {
		if err := c.Exec(ctx, "DELETE FROM thread_participant WHERE thread_id = ?", id); err != nil {
			return err
		}
		if err := c.Exec(ctx, "DELETE FROM comment_event WHERE comment_id IN (SELECT id FROM comment WHERE thread_id = ?)", id); err != nil {
			return err
		}
		if err := c.Exec(ctx, "DELETE FROM comment WHERE thread_id = ?", id); err != nil {
			return err
		}
		return c.Exec(ctx, "DELETE FROM thread WHERE id = ?", id)
	})
}

// Threads returns the prompt threads the data retention rules sweep, oldest first.
func (s *NoteStorage) Threads(ctx context.Context) ([]Thread, error) {
	db := client(s.db)
	roots, err := db.Select[model.Thread](ctx, "SELECT * FROM thread WHERE workspace_id <> '' ORDER BY rowid ASC")
	if err != nil {
		return nil, err
	}
	last, err := db.Select[threadLast](ctx, `SELECT c.thread_id AS id, c.created_at AS at
		FROM comment c JOIN thread t ON t.id = c.thread_id
		WHERE c.id <> c.thread_id AND t.deleted_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM comment n WHERE n.thread_id = c.thread_id AND n.id <> n.thread_id AND n.rowid > c.rowid)`)
	if err != nil {
		return nil, err
	}
	open, err := db.Select[noteID](ctx, `SELECT id FROM thread WHERE deleted_at IS NULL AND state IN (?, ?)
		UNION SELECT c.thread_id AS id FROM comment c JOIN thread t ON t.id = c.thread_id
		WHERE c.state IN (?, ?) AND t.deleted_at IS NULL`, model.NoteOpen, model.NoteWorking, model.NoteOpen, model.NoteWorking)
	if err != nil {
		return nil, err
	}
	latest, busy := map[string]*time.Time{}, map[string]bool{}
	for i := range last {
		latest[last[i].ID] = last[i].At
	}
	for _, row := range open {
		busy[row.ID] = true
	}
	threads := make([]Thread, 0, len(roots))
	for _, root := range roots {
		thread := Thread{ID: root.ID, LastAt: root.CreatedAt, Open: busy[root.ID]}
		if at := latest[root.ID]; at != nil {
			thread.LastAt = at
		}
		threads = append(threads, thread)
	}
	sort.SliceStable(threads, func(i, j int) bool {
		return threads[i].LastAt != nil && threads[j].LastAt != nil && threads[i].LastAt.Before(*threads[j].LastAt)
	})
	return threads, nil
}

// threadLast is when a thread's newest reply came, by thread.
type threadLast struct {
	ID string     `db:"id"`
	At *time.Time `db:"at"`
}

// noteID is a thread's ID, as Threads reads the open ones.
type noteID struct {
	ID string `db:"id"`
}

// DeleteAboutRun removes the threads about a run and their comments.
func (s *NoteStorage) DeleteAboutRun(ctx context.Context, runID string) error {
	return inTx(ctx, s.db, func(c conn) error {
		if err := c.Exec(ctx, "DELETE FROM comment WHERE thread_id IN (SELECT id FROM thread WHERE about_run_id = ?)", runID); err != nil {
			return err
		}
		return c.Exec(ctx, "DELETE FROM thread WHERE about_run_id = ?", runID)
	})
}

// DeleteAboutWorkflowRun removes a workflow run's prompt threads and their comments.
func (s *NoteStorage) DeleteAboutWorkflowRun(ctx context.Context, id string) error {
	return inTx(ctx, s.db, func(c conn) error {
		if err := c.Exec(ctx, "DELETE FROM comment WHERE thread_id IN (SELECT id FROM thread WHERE about_workflow_run_id = ?)", id); err != nil {
			return err
		}
		return c.Exec(ctx, "DELETE FROM thread WHERE about_workflow_run_id = ?", id)
	})
}
