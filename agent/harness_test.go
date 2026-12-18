package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// The generic harness replaces the prompt, system and model placeholders.
func TestHarnessCommand(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "mockcli")
	assert.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755))
	a := &Agent{Env: []string{
		"PATH=" + dir,
		"TASK_UI_HARNESS=mockcli",
		"TASK_UI_HARNESS_COMMAND=mockcli",
		`TASK_UI_HARNESS_ARGS=["run","{prompt}","{model}"]`,
		"TASK_UI_MODEL=allowed",
	}}
	program, args, stdin, err := a.harnessCommand("do it", "system text", dir)
	assert.NoError(t, err)
	assert.Equal(t, path, program)
	assert.Equal(t, []string{"run", "system text\n\ndo it", "allowed"}, args)
	assert.Equal(t, "", stdin)

	a.Env[3] = `TASK_UI_HARNESS_ARGS=["{system}","{model}"]`
	_, args, stdin, err = a.harnessCommand("do it", "system text", dir)
	assert.NoError(t, err)
	assert.Equal(t, []string{"system text", "allowed"}, args)
	assert.Equal(t, "do it", stdin)
}
