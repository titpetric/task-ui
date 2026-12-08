package note

import (
	"context"
	"log/slog"
	"sync"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/event"
	"github.com/titpetric/task-ui/runner"
)

// FailedRun reports a run a user started from a page that failed with a non-zero exit.
func FailedRun(run model.Run) bool {
	return run.State == string(model.StateFailed) && run.ExitCode != 0 &&
		run.Scheduled == 0 && run.ParentID == "" && run.UserID != "" &&
		!run.IsClaude() && !run.IsHost()
}

// UserReader reads a user by ID, as storage.UserStorage does.
type UserReader interface {
	Get(ctx context.Context, id string) (*model.User, error)
}

// Triager opens the triage thread of a failed run as its starter.
type Triager interface {
	TriageFailure(ctx context.Context, user *model.User, runID string) (*model.Note, error)
}

// FailureWatch opens a triage thread for every failed run a user started.
type FailureWatch struct {
	Events  *event.Bus
	Users   UserReader
	Triager Triager

	mu   sync.Mutex
	seen map[string]bool
}

// Run reads the runs topic until the context ends.
func (w *FailureWatch) Run(ctx context.Context) {
	if w.Events == nil {
		return
	}
	events, cancel := w.Events.Subscribe(runner.RunsTopic)
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			return
		case e, ok := <-events:
			if !ok {
				return
			}
			go w.handle(ctx, e)
		}
	}
}

// handle triages a failed run the first time its event arrives.
func (w *FailureWatch) handle(ctx context.Context, e event.Event) {
	run, ok := e.Data.(model.Run)
	if !ok || !FailedRun(run) || !w.once(run.ID) {
		return
	}
	w.triage(ctx, run)
}

// once reports the first event about a run, false after it.
func (w *FailureWatch) once(id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.seen == nil {
		w.seen = map[string]bool{}
	}
	if w.seen[id] {
		return false
	}
	w.seen[id] = true
	return true
}

// triage asks the board for the thread as the user who started the run.
func (w *FailureWatch) triage(ctx context.Context, run model.Run) {
	if w.Users == nil || w.Triager == nil {
		return
	}
	user, err := w.Users.Get(ctx, run.UserID)
	if err != nil {
		slog.Warn("failed run not triaged", "run", run.ID, "user", run.UserName, "err", err)
		return
	}
	thread, err := w.Triager.TriageFailure(ctx, user, run.ID)
	if err != nil {
		slog.Warn("failed run not triaged", "run", run.ID, "user", run.UserName, "err", err)
		return
	}
	slog.Info("failed run triaged", "run", run.ID, "thread", thread.ID, "user", run.UserName)
}
