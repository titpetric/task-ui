package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// The ask database is the flag, else the index of the project holding the working directory, else the workspace home's.
func TestAskPath(t *testing.T) {
	assert.Equal(t, "/data/ask.db", askPath("/data/ask.db"))
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("TASK_UI_HOME", "/home/ws/agent-data")
	assert.Equal(t, "/home/ws/agent-data/index/ask.db", askPath(""))

	project := filepath.Join(root, "repo", "task-ui")
	assert.NoError(t, os.MkdirAll(filepath.Join(project, "pkg"), 0o755))
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "agent-data", "task-ui"), 0o755))
	t.Chdir(filepath.Join(project, "pkg"))
	assert.Equal(t, filepath.Join(root, "agent-data", "task-ui", "index", "ask.db"), askPath(""))
}
