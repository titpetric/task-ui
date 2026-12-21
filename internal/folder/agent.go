package folder

import (
	"strings"

	"github.com/titpetric/task-ui/app/model"
)

// AgentPrefix starts a built-in agent terminal pinned to a harness and model resource.
const AgentPrefix = "@agent:"

// AgentID returns the ID of a built-in terminal for a harness and model resource.
func AgentID(harness, modelID string) string {
	return AgentPrefix + harness + ":" + modelID
}

// AgentCombo returns the folder's built-in terminal for a harness and model resource.
func (f *Folder) AgentCombo(harness, modelID, label string) *Job {
	if f == nil || harness == "" || modelID == "" {
		return nil
	}
	if label == "" {
		label = harness + " + " + modelID
	}
	job := &Job{
		Folder:       f.ID,
		Dir:          f.Rel,
		ID:           AgentID(harness, modelID),
		Label:        label,
		Kind:         "shell",
		Command:      []string{executable(), "agent", "shell"},
		Allow:        []string{model.RoleAdmin},
		Interactive:  true,
		AgentHarness: harness,
		AgentModelID: modelID,
	}
	job.Name = label
	job.Description = label + " in " + f.where() + "/"
	return job
}

// AgentJob returns the built-in terminal a combo ID names.
func (f *Folder) AgentJob(id string) *Job {
	rest, ok := strings.CutPrefix(id, AgentPrefix)
	if !ok {
		return nil
	}
	harness, modelID, ok := strings.Cut(rest, ":")
	if !ok || harness == "" || modelID == "" {
		return nil
	}
	return f.AgentCombo(harness, modelID, harness+" + "+modelID)
}

// IsAgent reports whether the job is a built-in agent terminal pinned to a model.
func (j *Job) IsAgent() bool {
	return j != nil && j.Kind == "shell" && strings.HasPrefix(j.ID, AgentPrefix)
}
