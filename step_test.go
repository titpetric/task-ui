package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A step's home is the flag, else the nearest project's context, then $TASK_UI_HOME, then $HOME.
func TestStepHome(t *testing.T) {
	t.Setenv("TASK_UI_HOME", "/ctx")
	t.Setenv("HOME", "/home/agent")
	assert.Equal(t, "/named", stepHome("/named"))
	assert.Equal(t, "/ctx", stepHome(""))
	t.Setenv("TASK_UI_HOME", "")
	assert.Equal(t, "/home/agent", stepHome(""))

	project := filepath.Join(t.TempDir(), "w", "repo", "p")
	home := filepath.Join(filepath.Dir(project), "..", "agent-data", "p")
	assert.NoError(t, os.MkdirAll(filepath.Join(project, "sub"), 0o755))
	assert.NoError(t, os.MkdirAll(home, 0o755))
	t.Chdir(filepath.Join(project, "sub"))
	assert.Equal(t, filepath.Clean(home), stepHome(""))
}

// A step without a command says how it is called.
func TestStepCommandUsage(t *testing.T) {
	t.Parallel()
	var stdout bytes.Buffer
	err := stepCommand(context.Background(), nil, &stdout)
	assert.Equal(t, stepUsage, err.Error())
	assert.Equal(t, "", stdout.String())
}
