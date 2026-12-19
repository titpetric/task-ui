package folder_test

import (
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
)

// @backup is the root's whole-instance backup, admin only.
func TestFolder_BackupJob(t *testing.T) {
	t.Parallel()
	root := &folder.Folder{ID: model.Default, Dir: t.TempDir()}
	job := root.Job(folder.BackupID)
	assert.NotNil(t, job)
	assert.False(t, job.IsShell())
	assert.False(t, job.Interactive)
	assert.False(t, job.TakesArgs)
	assert.Equal(t, "backup-data", job.Command[len(job.Command)-1])
	assert.Equal(t, []string{model.RoleAdmin}, job.Allow)
	assert.Equal(t, "internal/@backup", job.Key())

	assert.Nil(t, checkout(t).Job(folder.BackupID))
	assert.Nil(t, (*folder.Folder)(nil).BackupJob())
}
