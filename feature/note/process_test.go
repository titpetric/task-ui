package note

import (
	"os"
	"testing"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// Processes answers nothing for no sessions, and one row per held process,
// longest idle first, with the session's own details.
func TestLiveSessions_Processes(t *testing.T) {
	t.Parallel()
	var none *LiveSessions
	assert.Equal(t, 0, len(none.Processes()))

	earlier := time.Unix(100, 0)
	later := time.Unix(200, 0)
	held := &LiveSessions{procs: map[string]*liveProcess{
		"second": {
			threadID: "second", root: &model.Note{Body: "the later question"}, pgid: os.Getpid(),
			userID: "u1", userName: "ann", folder: "internal", dir: "repo", session: "s1", last: later,
		},
		"first": {
			threadID: "first", root: &model.Note{Body: "the earlier question"}, pgid: os.Getpid(),
			userID: "u2", userName: "bob", folder: "malta", dir: "apps", session: "s2", last: earlier,
			current: &model.LiveTurn{},
		},
	}}

	out := held.Processes()
	assert.Equal(t, 2, len(out))
	assert.Equal(t, "first", out[0].ThreadID)
	assert.Equal(t, "the earlier question", out[0].Question)
	assert.Equal(t, true, out[0].Active)
	assert.Equal(t, "bob", out[0].UserName)
	assert.Equal(t, "malta", out[0].Folder)
	assert.Equal(t, "apps", out[0].Dir)
	assert.Equal(t, "s2", out[0].Session)
	assert.Equal(t, os.Getpid(), out[0].PID)
	assert.True(t, out[0].RSS > 0, "the test process is resident")
	assert.Equal(t, "second", out[1].ThreadID)
	assert.Equal(t, false, out[1].Active)
}
