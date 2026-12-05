//go:build integration

package step

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A step runs its command into the run's log, records the step in the run's state, and a failure carries the end of the log.
func TestRun(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	home := t.TempDir()
	report, err := Run(ctx, home, "r1", "build", []string{"sh", "-c", "echo built"})
	assert.NoError(t, err)
	assert.Equal(t, 0, report.Exit)
	assert.Equal(t, "sh -c echo built", report.Command)
	data, err := os.ReadFile(report.Log)
	assert.NoError(t, err)
	assert.Contains(t, string(data), "built")

	statePath, _ := Paths(home, "r1")
	state, err := os.ReadFile(statePath)
	assert.NoError(t, err)
	assert.Contains(t, string(state), `"step": "build"`)
	assert.Contains(t, string(state), `"exit": 0`)

	report, err = Run(ctx, home, "r1", "test", []string{"sh", "-c", "echo boom >&2; exit 3"})
	var exitErr *exec.ExitError
	assert.True(t, errors.As(err, &exitErr), "a failed step answers the command's exit")
	assert.Equal(t, 3, report.Exit)
	assert.Contains(t, report.Tail, "boom")
	assert.True(t, strings.HasSuffix(report.Log, "test.log"))

	state, err = os.ReadFile(statePath)
	assert.NoError(t, err)
	assert.Equal(t, 2, strings.Count(string(state), `"step":`), "both steps are in the record")
}

// A step without a name is the next numbered one, and a name that is not a filename becomes one.
func TestRunNames(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	report, err := Run(context.Background(), home, "../run", "", []string{"true"})
	assert.NoError(t, err)
	assert.True(t, strings.HasSuffix(report.Log, "step-01.log"))
	assert.Contains(t, report.Log, "run")
}
