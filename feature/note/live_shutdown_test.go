package note

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/runner"
)

// closePipe is a live process's stdin, closing the process with it.
type closePipe struct {
	done chan struct{}
	once sync.Once
}

func (p *closePipe) Write(b []byte) (int, error) { return len(b), nil }

func (p *closePipe) Close() error {
	p.once.Do(func() { close(p.done) })
	return nil
}

// TestLiveProcess_drainWaitsForTurn holds a shutdown back until the turn answers.
func TestLiveProcess_drainWaitsForTurn(t *testing.T) {
	t.Parallel()
	pipe := &closePipe{done: make(chan struct{})}
	proc := &liveProcess{threadID: "t", stdin: pipe, done: pipe.done, grace: time.Millisecond, current: &model.LiveTurn{}}
	live := &LiveSessions{procs: map[string]*liveProcess{"t": proc}, Grace: time.Millisecond}

	go func() {
		time.Sleep(60 * time.Millisecond)
		proc.mu.Lock()
		proc.current = nil
		proc.mu.Unlock()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	started := time.Now()
	live.Shutdown(ctx)
	assert.True(t, time.Since(started) >= 50*time.Millisecond, "the shutdown waits for the turn")

	select {
	case <-pipe.done:
	default:
		t.Fatal("the shutdown left the process running")
	}
}

// TestLiveProcess_drainDeadline cuts a turn that outlives the budget, leaving it queued for the next start.
func TestLiveProcess_drainDeadline(t *testing.T) {
	t.Parallel()
	pipe := &closePipe{done: make(chan struct{})}
	proc := &liveProcess{threadID: "t", stdin: pipe, done: pipe.done, grace: time.Millisecond, current: &model.LiveTurn{}}
	live := &LiveSessions{procs: map[string]*liveProcess{"t": proc}, Grace: time.Millisecond}

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	live.Shutdown(ctx)

	proc.mu.Lock()
	busy := proc.current != nil
	proc.mu.Unlock()
	assert.True(t, busy, "the turn is left for the next start")

	select {
	case <-pipe.done:
	default:
		t.Fatal("the shutdown left the process running")
	}
}

// TestLiveSessions_Resume refuses a board that is closing or has no store.
func TestLiveSessions_Resume(t *testing.T) {
	t.Parallel()
	live := &LiveSessions{}
	assert.False(t, live.Resume(&model.Note{}, runner.Request{}))

	live.closing.Store(true)
	assert.False(t, live.Resume(&model.Note{}, runner.Request{}))
}

// TestLiveSessions_Queued answers nothing without a store.
func TestLiveSessions_Queued(t *testing.T) {
	t.Parallel()
	turn, ok := (&LiveSessions{}).Queued(context.Background(), "t")
	assert.False(t, ok)
	assert.Nil(t, turn)
}
