package workflow

import (
	"context"
	"fmt"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/folder"
)

// Projects lists the projects of a workspace in the order a workflow over it walks them. A run walks every step once per project: a step inside a project runs at the same path in every project in turn, a prompt at the workspace root asks in the root of every project, and any other step runs as written. app.Catalogue is one.
type Projects interface {
	WorkspaceProjects(ctx context.Context, workspace string) []*folder.Folder
}

// Expand returns the steps a run over the workspace's projects walks, with the project index of each.
func Expand(steps []model.WorkflowStep, workspace string, projects []string) ([]model.WorkflowStep, []int) {
	listed := map[string]bool{}
	for _, project := range projects {
		listed[project] = true
	}
	expanded := make([]model.WorkflowStep, 0, len(steps)*len(projects))
	groups := make([]int, 0, cap(expanded))
	for i, project := range projects {
		for _, step := range steps {
			switch name, rest, ok := projectOf(step.Folder, workspace); {
			case ok && listed[name] && !step.IsWorkflow():
				step.Folder = folder.Join(workspace, project+rest)
			case step.IsPrompt() && atRoot(step.Folder, workspace):
				step.Folder = folder.Join(workspace, project)
			}
			expanded = append(expanded, step)
			groups = append(groups, i)
		}
	}
	return expanded, groups
}

// atRoot reports whether a step's place is the root of the workspace the run walks: none, or the workspace's own folder.
func atRoot(id, workspace string) bool {
	return id == "" || id == workspace
}

// projectOf returns the project name and the path below it of a folder ID in workspace; false outside the workspace.
func projectOf(id, workspace string) (name, rest string, ok bool) {
	rel := id
	if workspace != "" && workspace != model.Default {
		if rel, ok = strings.CutPrefix(id, workspace+"/"); !ok {
			return "", "", false
		}
	}
	if rel == "" || rel == model.Default {
		return "", "", false
	}
	name, rest, _ = strings.Cut(rel, "/")
	if rest != "" {
		rest = "/" + rest
	}
	return name, rest, true
}

// over returns the steps a workflow run walks, with the project index of each, and the projects by folder ID.
func (r *Runner) over(ctx context.Context, wf *model.Workflow, steps []model.WorkflowStep) ([]model.WorkflowStep, []int, map[string]*folder.Folder, error) {
	if wf == nil || wf.RunsOver == "" {
		return steps, make([]int, len(steps)), nil, nil
	}
	var folders []*folder.Folder
	if r.Projects != nil {
		folders = r.Projects.WorkspaceProjects(ctx, wf.RunsOver)
	}
	if len(folders) == 0 {
		return nil, nil, nil, fmt.Errorf("the workspace %s has no projects to run over", wf.RunsOver)
	}
	byID := map[string]*folder.Folder{}
	names := make([]string, 0, len(folders))
	for _, f := range folders {
		byID[f.ID] = f
		name, _, _ := projectOf(f.ID, wf.RunsOver)
		names = append(names, name)
	}
	expanded, groups := Expand(steps, wf.RunsOver, names)
	return expanded, groups, byID, nil
}
