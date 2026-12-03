package runner

import (
	"testing"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
)

// A run over its memory limit ends killed, with the reason kept for the page.
func TestSession_KillForMemory(t *testing.T) {
	t.Parallel()
	run := &model.Run{ID: "r1", State: model.StateRunning, TermCols: 80, TermRows: 24}
	session := NewSession(run, &folder.Folder{}, &folder.Job{})
	session.KillForMemory("over 1KiB", time.Second)
	status := session.outcome(137)
	assert.Equal(t, model.StateKilled, status.State)
	assert.Equal(t, "over 1KiB", status.Message)
	assert.Equal(t, "over 1KiB", run.Message)
}
