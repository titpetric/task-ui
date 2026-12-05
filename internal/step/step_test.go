package step

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A state names its run, its steps and when it last changed.
func TestState(t *testing.T) {
	t.Parallel()
	state := State{Run: "r1", Updated: "2026-12-05T10:00:00Z", Steps: []Record{{Step: "build", Exit: 0}}}
	assert.Equal(t, "r1", state.Run)
	assert.Len(t, state.Steps, 1)
}

// A record names the step, the command, the exit code, the log and the two stamps.
func TestRecord(t *testing.T) {
	t.Parallel()
	record := Record{Step: "test", Command: "go test ./...", Exit: 1, Log: "/logs/r/test.log"}
	assert.Equal(t, "test", record.Step)
	assert.Equal(t, 1, record.Exit)
}

// A report names the command, its exit, its log and the end of a failed run's output.
func TestReport(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "make test", Report{Command: "make test"}.Command)
}

// Paths names the state file and the log directory of a run.
func TestPaths(t *testing.T) {
	t.Parallel()
	statePath, logDir := Paths("/home/agent-data", "abc")
	assert.Equal(t, "/home/agent-data/state/session/abc.json", statePath)
	assert.Equal(t, "/home/agent-data/logs/abc", logDir)
}

// A run's name keeps to the characters a filename holds.
func TestClean(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "a-b-c", clean("a/b c"))
	assert.Equal(t, "", clean("../"))
}
