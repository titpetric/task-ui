package note

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/runner"
)

// A nil session set answers nothing and stops nothing.
func TestLiveSessions(t *testing.T) {
	t.Parallel()
	var live *LiveSessions
	assert.False(t, live.Dispatch(nil, nil, runner.Request{}, nil))
	assert.Len(t, live.SessionIDs(t.Context()), 0)
	live.Stop("th1")
	live.Fail(t.Context(), "th1", "stopped")
	assert.False(t, live.has(t.Context(), "th1"))
}

// The constructor keeps the board and the store it is given.
func TestNewLiveSessions(t *testing.T) {
	t.Parallel()
	board := &Board{}
	live := NewLiveSessions(nil, board)
	assert.NotNil(t, live)
	assert.Equal(t, board, live.board)
	assert.Len(t, live.procs, 0)
}
