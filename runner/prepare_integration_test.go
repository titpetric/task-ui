//go:build integration

package runner_test

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/runner"
)

// TestManagerPrepare runs a prepared command and leaves no session behind.
func TestManagerPrepare(t *testing.T) {
	t.Parallel()
	m := runner.New(runner.Options{Integrations: fixedIntegrations{user: ""}})
	f := &folder.Folder{ID: "internal", Dir: t.TempDir()}
	job := &folder.Job{ID: "exec", Command: []string{"true"}}

	cmd, cleanup, err := m.Prepare(t.Context(), runner.Request{Folder: f, Job: job, ID: "01run", Cols: 120, Rows: 40})
	assert.NoError(t, err)
	assert.NotNil(t, cleanup)
	assert.Len(t, cmd.Args, 5, "bash, the flags and the job command")
	assert.Equal(t, "bash", cmd.Args[0])
	assert.Equal(t, "01run", prepareEnv(cmd.Env, "TASK_UI_RUN_ID"))
	assert.Equal(t, "sk-1", prepareEnv(cmd.Env, "CLAUDE_CODE_OAUTH_TOKEN"))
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
