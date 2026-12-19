//go:build integration

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// backup-data writes the whole-instance archive with the compose file and prints its path.
func TestBackupData(t *testing.T) {
	t.Chdir(t.TempDir())
	data := t.TempDir()
	keys := t.TempDir()
	out := filepath.Join(t.TempDir(), "out")
	compose := filepath.Join(t.TempDir(), "compose.yml")
	assert.NoError(t, os.MkdirAll(filepath.Join(data, "workspaces"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(data, "task-ui.db"), []byte("db"), 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(keys, "key"), []byte("key"), 0o600))
	assert.NoError(t, os.WriteFile(compose, []byte("services: {}\n"), 0o644))
	t.Setenv("TASK_UI_DATA", data)
	t.Setenv("TASK_UI_SSH_DIR", keys)
	t.Setenv("TASK_UI_WORKSPACE", filepath.Join(data, "workspaces"))
	t.Setenv("TASK_UI_COMPOSE_FILE", compose)
	t.Setenv("TASK_UI_ARTIFACTS", "")
	t.Setenv("PATH", "/nonexistent")

	var outBuffer stringsBuilder
	assert.NoError(t, backupData(context.Background(), []string{"-out", out}, &outBuffer))
	assert.Contains(t, outBuffer.text, "compose: compose/compose.yml")
	matches, err := filepath.Glob(filepath.Join(out, "task-ui-*.tgz"))
	assert.NoError(t, err)
	assert.Equal(t, 1, len(matches))
}

// stringsBuilder collects command output in tests.
type stringsBuilder struct {
	text string
}

// Write appends bytes to the builder.
func (b *stringsBuilder) Write(data []byte) (int, error) {
	b.text += string(data)
	return len(data), nil
}
