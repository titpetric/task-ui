package folder

import (
	"strings"

	"github.com/titpetric/task-ui/app/model"
)

// CleanupID is the ID of the root's cleanup job: task-ui cleanup, which
// applies the Data retention settings.
const CleanupID = "@cleanup"

// CleanupJob returns a workspace's cleanup job, task-ui cleanup, or nil for a folder it does not run in, a directory inside one.
// Admins run it by hand, on the daily schedule task-ui seeds, or in a workflow step; --dry-run prints what would go.
func (f *Folder) CleanupJob() *Job {
	if f == nil || f.Rel != "" || f.ID == "" || strings.Contains(f.ID, "/") {
		return nil
	}
	job := &Job{
		Folder:  f.ID,
		ID:      CleanupID,
		Kind:    "cleanup",
		Command: []string{executable(), "cleanup"},
		Allow:   []string{model.RoleAdmin},
	}
	job.Name = "cleanup"
	job.Description = "Apply the Data retention settings: remove what they let go"
	job.TakesArgs = true
	return job
}
