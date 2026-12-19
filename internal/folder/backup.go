package folder

import (
	"github.com/titpetric/task-ui/app/model"
)

// BackupID is the ID of the root's whole-instance backup job: task-ui backup-data.
const BackupID = "@backup"

// BackupJob returns the root's whole-instance backup job, or nil for any other folder.
func (f *Folder) BackupJob() *Job {
	if f == nil || f.ID != model.Default || f.Rel != "" {
		return nil
	}
	job := &Job{
		Folder:  f.ID,
		ID:      BackupID,
		Kind:    "backup",
		Command: []string{executable(), "backup-data"},
		Allow:   []string{model.RoleAdmin},
	}
	job.Name = "backup"
	job.Description = "Archive /data, /keys and the compose file into a .tgz artifact"
	return job
}
