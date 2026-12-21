package folder_test

import (
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
)

// A built-in agent terminal pins a harness and model resource in the job ID.
func TestFolder_AgentCombo(t *testing.T) {
	t.Parallel()
	f := &folder.Folder{ID: "acme/api", Dir: t.TempDir()}
	id := folder.AgentID("claude", "res-1")
	job := f.Job(id)
	assert.NotNil(t, job)
	assert.True(t, job.IsAgent())
	assert.True(t, job.IsShell())
	assert.Equal(t, "claude", job.AgentHarness)
	assert.Equal(t, "res-1", job.AgentModelID)
	assert.Equal(t, "claude + res-1", job.Label)
	assert.Equal(t, []string{model.RoleAdmin}, job.Allow)
	assert.Equal(t, id, job.ID)
	assert.Nil(t, f.AgentCombo("", "res-1", "x"))
	assert.Nil(t, f.AgentCombo("claude", "", "x"))
	assert.Nil(t, f.AgentJob("@agent:claude"))
	assert.Nil(t, (*folder.Folder)(nil).AgentCombo("claude", "res-1", "x"))
}
