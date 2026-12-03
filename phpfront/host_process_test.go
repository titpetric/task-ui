package phpfront

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// Processes cross into the script as one array per session, its resident
// bytes in the integer range a script reads.
func TestProcesses(t *testing.T) {
	t.Parallel()
	out := processes([]Process{{
		ThreadID: "t1", Question: "why", PID: 42, RSS: 6 << 30, Active: true,
		UserID: "u1", UserName: "ann", Folder: "internal", Dir: "repo", Session: "s1", Idle: "2026-12-03T10:00:00Z",
	}})
	assert.Equal(t, 1, out.Len())
	row := at(t, out, 0)
	assert.Equal(t, "t1", text(t, row, "thread_id"))
	assert.Equal(t, "why", text(t, row, "question"))
	assert.Equal(t, int64(42), number(t, row, "pid"))
	assert.Equal(t, int64(6<<30), number(t, row, "rss"))
	assert.True(t, flag(t, row, "active"), "the session is working")
	assert.Equal(t, "ann", text(t, row, "user_name"))
	assert.Equal(t, "repo", text(t, row, "dir"))
	assert.Equal(t, "s1", text(t, row, "session"))
	assert.Equal(t, "2026-12-03T10:00:00Z", text(t, row, "idle"))
}
