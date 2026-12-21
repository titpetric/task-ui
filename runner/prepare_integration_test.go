//go:build integration

package runner_test

import (
	"context"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// TestManagerPrepare runs a prepared command and leaves no session behind.
func TestManagerPrepare(t *testing.T) {
	t.Parallel()
	m := runner.New(runner.Options{})
	f := &folder.Folder{ID: "internal", Dir: t.TempDir()}
	job := &folder.Job{ID: "exec", Command: []string{"true"}}

	cmd, cleanup, err := m.Prepare(t.Context(), runner.Request{Folder: f, Job: job, ID: "01run", Cols: 120, Rows: 40})
	assert.NoError(t, err)
	assert.NotNil(t, cleanup)
	assert.Len(t, cmd.Args, 5, "bash, the flags and the job command")
	assert.Equal(t, "bash", cmd.Args[0])
	assert.Equal(t, "01run", prepareEnv(cmd.Env, "TASK_UI_RUN_ID"))
	assert.Len(t, m.List(), 0, "no session is registered")
	assert.NoError(t, cmd.Run())
	cleanup()
}

// prepareEnv returns the value of name in a prepared run's environment.
func prepareEnv(env []string, name string) string {
	prefix := name + "="
	value := ""
	for _, entry := range env {
		if len(entry) >= len(prefix) && entry[:len(prefix)] == prefix {
			value = entry[len(prefix):]
		}
	}
	return value
}

// A built-in agent combo pins its harness and model resource instead of the default profile.
func TestManagerPrepareAgentCombo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	defer db.Close()

	agents := storage.NewAgentStorage(db)
	resource := &model.ModelResource{Name: "GPU Qwen", Provider: "openai", BaseURL: "http://gpu:8080/v1", Model: "qwen4"}
	assert.NoError(t, agents.Models.Create(ctx, resource))
	assert.NoError(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u1", Harness: "opencode", DefaultAgent: true}))
	m := runner.New(runner.Options{Agents: agents})
	f := &folder.Folder{ID: "internal", Dir: t.TempDir()}
	job := f.AgentCombo("claude", resource.ID, "claude + qwen4")
	assert.NotNil(t, job)

	cmd, cleanup, err := m.Prepare(ctx, runner.Request{Folder: f, Job: job, ID: "04run", Cols: 120, Rows: 40, Env: []string{
		"TASK_UI_AGENT_HARNESS_PIN=claude",
		"TASK_UI_AGENT_MODEL_ID=" + resource.ID,
	}})
	assert.NoError(t, err)
	assert.Equal(t, "claude", prepareEnv(cmd.Env, "TASK_UI_HARNESS"))
	assert.Equal(t, "qwen4", prepareEnv(cmd.Env, "ANTHROPIC_MODEL"))
	assert.Equal(t, "http://gpu:8080/v1", prepareEnv(cmd.Env, "ANTHROPIC_BASE_URL"))
	cleanup()
}

// A run without an agent takes the default agent's harness and model resource, including the latest change.
func TestManagerPrepareDefaultAgentEnv(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	defer db.Close()

	agents := storage.NewAgentStorage(db)
	resource := &model.ModelResource{Name: "gpu", Provider: "openai", BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder", DefaultResource: true}
	assert.NoError(t, agents.Models.Create(ctx, resource))
	assert.NoError(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u1", Harness: "opencode", DefaultAgent: true}))
	m := runner.New(runner.Options{Agents: agents})
	f := &folder.Folder{ID: "internal", Dir: t.TempDir()}
	job := &folder.Job{ID: "exec", Command: []string{"true"}}

	cmd, cleanup, err := m.Prepare(ctx, runner.Request{Folder: f, Job: job, ID: "02run", Cols: 120, Rows: 40})
	assert.NoError(t, err)
	assert.Equal(t, "opencode", prepareEnv(cmd.Env, "TASK_UI_HARNESS"))
	assert.Equal(t, "http://gpu:8080/v1", prepareEnv(cmd.Env, "OPENAI_BASE_URL"))
	assert.Equal(t, "qwen3-coder", prepareEnv(cmd.Env, "OPENAI_MODEL"))
	cleanup()

	assert.NoError(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u1", Harness: "pi", DefaultAgent: true}))
	cmd, cleanup, err = m.Prepare(ctx, runner.Request{Folder: f, Job: job, ID: "03run", Cols: 120, Rows: 40})
	assert.NoError(t, err)
	assert.Equal(t, "pi", prepareEnv(cmd.Env, "TASK_UI_HARNESS"))
	assert.Equal(t, "qwen3-coder", prepareEnv(cmd.Env, "OPENAI_MODEL"))
	cleanup()
}
