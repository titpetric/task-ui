package note

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/event"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/runner"
)

// A failed run is one a person started from a page with a non-zero exit.
func TestFailedRun(t *testing.T) {
	t.Parallel()
	base := model.Run{State: model.StateFailed, ExitCode: 2, UserID: "u1", UserName: "ops", Job: "build"}
	assert.True(t, FailedRun(base))
	for name, edit := range map[string]func(*model.Run){
		"ok":        func(run *model.Run) { run.State = model.StateOK },
		"exit zero": func(run *model.Run) { run.ExitCode = 0 },
		"killed":    func(run *model.Run) { run.State = model.StateKilled },
		"scheduled": func(run *model.Run) { run.Scheduled = 1 },
		"child":     func(run *model.Run) { run.ParentID = "r0" },
		"no user":   func(run *model.Run) { run.UserID = "" },
		"claude":    func(run *model.Run) { run.Folder, run.Job = model.Default, model.PromptJob },
		"host":      func(run *model.Run) { run.Job = model.HostJob("web1") },
	} {
		run := base
		edit(&run)
		assert.False(t, FailedRun(run), name)
	}
}

// triaged is a triager that records the runs asked of it.
type triaged struct {
	runs  []string
	users []string
	calls chan string
}

var _ Triager = (*triaged)(nil)

func (t *triaged) TriageFailure(_ context.Context, user *model.User, runID string) (*model.Note, error) {
	t.runs = append(t.runs, runID)
	t.users = append(t.users, user.Name)
	if t.calls != nil {
		t.calls <- runID
	}
	return &model.Note{ID: "n-" + runID}, nil
}

// readers returns one user, whoever is asked for.
type readers struct{ user *model.User }

var _ UserReader = readers{}

func (r readers) Get(context.Context, string) (*model.User, error) { return r.user, nil }

// A reader answers with the user the watch runs as.
func TestUserReader(t *testing.T) {
	t.Parallel()
	user, err := readers{user: &model.User{Name: "ops"}}.Get(context.Background(), "u1")
	assert.NoError(t, err)
	assert.Equal(t, "ops", user.Name)
}

// A triager answers with the thread of the run it was asked about.
func TestTriager(t *testing.T) {
	t.Parallel()
	thread, err := (&triaged{}).TriageFailure(context.Background(), &model.User{Name: "ops"}, "r1")
	assert.NoError(t, err)
	assert.Equal(t, "n-r1", thread.ID)
}

// A failed run opens one thread, as the user who started it; the same run
// again is no second thread, and a run that ended otherwise is left alone.
func TestFailureWatch_Handle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	triager := &triaged{}
	watch := &FailureWatch{Users: readers{user: &model.User{Name: "ops"}}, Triager: triager}
	run := model.Run{ID: "r1", State: model.StateFailed, ExitCode: 1, UserID: "u1", UserName: "ops", Job: "build"}

	watch.handle(ctx, event.Event{Data: run})
	watch.handle(ctx, event.Event{Data: run})
	ok := run
	ok.State = model.StateOK
	watch.handle(ctx, event.Event{Data: ok})
	watch.handle(ctx, event.Event{Data: "not a run"})

	assert.Equal(t, []string{"r1"}, triager.runs)
	assert.Equal(t, []string{"ops"}, triager.users)
}

// The runs topic carries a failed run to its triage.
func TestFailureWatch_Run(t *testing.T) {
	t.Parallel()
	bus := event.NewBus()
	calls := make(chan string, 1)
	triager := &triaged{calls: calls}
	watch := &FailureWatch{Events: bus, Users: readers{user: &model.User{Name: "ops"}}, Triager: triager}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		watch.Run(ctx)
		close(done)
	}()

	run := model.Run{ID: "r2", State: model.StateFailed, ExitCode: 1, UserID: "u1", UserName: "ops", Job: "build"}
	deadline := time.After(time.Second)
	for {
		bus.Publish(runner.RunsTopic, "run", run)
		select {
		case id := <-calls:
			cancel()
			<-done
			assert.Equal(t, "r2", id)
			return
		case <-deadline:
			cancel()
			<-done
			t.Fatal("the failed run was not triaged")
		default:
			runtime.Gosched()
		}
	}
}
