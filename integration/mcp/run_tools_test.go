package mcp

import (
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// A run that succeeded feeds no output to the context; a failed one feeds 40 lines, and the caller's count wins.
func TestOutputLines(t *testing.T) {
	t.Parallel()
	ok := &model.Run{State: model.StateOK}
	failed := &model.Run{State: model.StateFailed, ExitCode: 1}
	running := &model.Run{State: model.StateRunning}
	forty, zero := 40, 0

	assert.Equal(t, 0, outputLines(ok, nil), "a successful run names its page and not its output")
	assert.Equal(t, 40, outputLines(failed, nil), "a failed run carries the end of its output")
	assert.Equal(t, 40, outputLines(running, nil), "a running run carries the end of its output")
	assert.Equal(t, 40, outputLines(ok, &forty), "a caller's count wins")
	assert.Equal(t, 0, outputLines(failed, &zero), "a caller asking for none gets none")
}

// A forced run needs the user's confirmation; an ordinary run does not.
func TestForceConfirmed(t *testing.T) {
	t.Parallel()
	assert.NoError(t, forceConfirmed(false, false))
	assert.NoError(t, forceConfirmed(false, true))
	assert.NoError(t, forceConfirmed(true, true))
	assert.ErrorContains(t, forceConfirmed(true, false), "confirm true")
}
