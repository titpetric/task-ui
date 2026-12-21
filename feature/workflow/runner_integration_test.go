//go:build integration

package workflow_test

import (
	"context"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/recording"
	"github.com/titpetric/task-ui/feature/workflow"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// The run of a workflow's step sits under the workflow run, so the
// sidebar's roots leave it out and the workflow run's page lists it.
func TestRunnerStepParent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	defer db.Close()

	runs, workspaces := storage.NewRunStorage(db), storage.NewWorkspaceStorage(db)
	assert.NoError(t, workspaces.Create(ctx, &model.Workspace{Folder: "malta", Title: "malta"}))
	manager := runner.New(runner.Options{Runs: runs, Workspaces: workspaces, Recordings: &recording.Store{Root: t.TempDir()}})
	infra := &folder.Folder{ID: "malta/infra", Dir: t.TempDir(), Jobs: []*folder.Job{job("build", "echo built")}}
	workflows, flows := storage.NewWorkflowStorage(db), storage.NewWorkflowRunStorage(db)
	wf := &model.Workflow{Name: "release"}
	assert.NoError(t, workflows.Create(ctx, wf, []model.WorkflowStep{{Kind: model.StepJob, Folder: "malta/infra", Job: "build"}}))

	r := workflow.New(workflows, flows, catalogue{"malta/infra": infra}, manager)
	run, err := r.Start(ctx, wf, &model.User{ID: "u1", Name: "ops"}, "")
	assert.NoError(t, err)
	<-r.Done(run.ID)

	children, err := runs.Children(ctx, run.ID)
	assert.NoError(t, err)
	assert.Len(t, children, 1)
	assert.Equal(t, "build", children[0].Job)
	assert.Equal(t, storage.ParentWorkflowRun, children[0].ParentKind)

	roots, err := runs.List(ctx, storage.RunFilter{Roots: true})
	assert.NoError(t, err)
	assert.Len(t, roots, 0, "the sidebar lists the workflow run and not its step")
}

// A nested workflow's failed job carries its run message back to the workflow that started it.
func TestRunnerNestedFailureMessage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	defer db.Close()

	runs, workspaces := storage.NewRunStorage(db), storage.NewWorkspaceStorage(db)
	assert.NoError(t, workspaces.Create(ctx, &model.Workspace{Folder: "malta", Title: "malta"}))
	manager := runner.New(runner.Options{Runs: runs, Workspaces: workspaces, Recordings: &recording.Store{Root: t.TempDir()}})
	infra := &folder.Folder{ID: "malta/infra", Dir: t.TempDir(), Jobs: []*folder.Job{{ID: "broken", Folder: "malta/infra"}}}
	workflows, flows := storage.NewWorkflowStorage(db), storage.NewWorkflowRunStorage(db)
	inner := &model.Workflow{Name: "inner"}
	assert.NoError(t, workflows.Create(ctx, inner, []model.WorkflowStep{{Kind: model.StepJob, Folder: "malta/infra", Job: "broken"}}))
	outer := &model.Workflow{Name: "outer"}
	assert.NoError(t, workflows.Create(ctx, outer, []model.WorkflowStep{{Kind: model.StepWorkflow, WorkflowRef: inner.ID}}))

	r := workflow.New(workflows, flows, catalogue{"malta/infra": infra}, manager)
	run, err := r.Start(ctx, outer, &model.User{ID: "u1", Name: "ops"}, "")
	assert.NoError(t, err)
	<-r.Done(run.ID)

	ended, err := flows.Get(ctx, run.ID)
	assert.NoError(t, err)
	assert.Equal(t, model.StateFailed, ended.State)
	assert.Contains(t, ended.Message, "the job has no command")
}
