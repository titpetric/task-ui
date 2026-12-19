package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// selectCompose keeps only compose files that reference task-ui's image.
func TestSelectCompose(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	task := filepath.Join(root, "task-ui", "compose.yml")
	other := filepath.Join(root, "other", "compose.yml")
	assert.NoError(t, os.MkdirAll(filepath.Dir(task), 0o755))
	assert.NoError(t, os.MkdirAll(filepath.Dir(other), 0o755))
	assert.NoError(t, os.WriteFile(task, []byte("services:\n  task:\n    image: registry.cdn.si/task-ui\n"), 0o644))
	assert.NoError(t, os.WriteFile(other, []byte("services:\n  web:\n    image: nginx:latest\n"), 0o644))
	assert.Equal(t, []string{task}, selectCompose([]string{task, other}, "registry.cdn.si/task-ui:latest"))
	assert.Nil(t, selectCompose([]string{task}, ""))
	assert.Nil(t, selectCompose([]string{task}, "<no value>"))
}

// imageTokens strips a digest or tag from an image reference.
func TestImageTokens(t *testing.T) {
	t.Parallel()
	assert.Equal(t, []string{"registry.cdn.si/task-ui:latest", "registry.cdn.si/task-ui"}, imageTokens("registry.cdn.si/task-ui:latest"))
	assert.Equal(t, []string{"registry.cdn.si/task-ui@sha256:abc", "registry.cdn.si/task-ui"}, imageTokens("registry.cdn.si/task-ui@sha256:abc"))
	assert.Equal(t, []string{"task-ui"}, imageTokens("task-ui"))
	assert.Nil(t, imageTokens(""))
}

// regularFiles drops missing paths, directories and duplicates.
func TestRegularFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	file := filepath.Join(root, "compose.yml")
	assert.NoError(t, os.WriteFile(file, []byte("services: {}\n"), 0o644))
	assert.Equal(t, []string{file}, regularFiles([]string{file, file, root, filepath.Join(root, "missing")}))
}
