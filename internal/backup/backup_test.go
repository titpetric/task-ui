package backup_test

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/backup"
)

// A backup archives data, keys and compose files together and skips the output directory.
func TestCreate(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	data := filepath.Join(root, "data")
	keys := filepath.Join(root, "keys")
	assert.NoError(t, os.MkdirAll(filepath.Join(data, "workspaces"), 0o755))
	assert.NoError(t, os.MkdirAll(keys, 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(data, "task-ui.db"), []byte("db"), 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(data, "workspaces", "README.md"), []byte("# workspace\n"), 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(keys, "task_encryption_ed25519.key"), []byte("secret"), 0o600))
	compose := filepath.Join(data, "compose.yml")
	assert.NoError(t, os.WriteFile(compose, []byte("services: {}\n"), 0o644))
	assert.NoError(t, os.MkdirAll(filepath.Join(data, "backups"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(data, "backups", "old.tgz"), []byte("old"), 0o600))

	result, err := backup.Create(context.Background(), backup.Options{
		DataDir: data, KeysDir: keys, Compose: []string{compose}, OutDir: filepath.Join(data, "backups"),
		Now: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC),
	})
	assert.NoError(t, err)
	var _ backup.Result = result
	assert.Equal(t, filepath.Join(data, "backups", "task-ui-20261219-100000.tgz"), result.Path)
	assert.Contains(t, result.Compose, "compose/compose.yml")

	file, err := os.Open(result.Path)
	assert.NoError(t, err)
	defer file.Close()
	info, err := file.Stat()
	assert.NoError(t, err)
	assert.Equal(t, int64(0o600), int64(info.Mode().Perm()))
	gz, err := gzip.NewReader(file)
	assert.NoError(t, err)
	reader := tar.NewReader(gz)
	entries := map[string]string{}
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		assert.NoError(t, err)
		body, err := io.ReadAll(reader)
		assert.NoError(t, err)
		entries[header.Name] = string(body)
	}
	assert.Equal(t, "db", entries["data/task-ui.db"])
	assert.Equal(t, "# workspace\n", entries["data/workspaces/README.md"])
	assert.Equal(t, "secret", entries["keys/task_encryption_ed25519.key"])
	assert.Equal(t, "services: {}\n", entries["compose/compose.yml"])
	_, old := entries["data/backups/old.tgz"]
	assert.False(t, old, "the backup output directory is excluded")
	_, manifest := entries["manifest.json"]
	assert.True(t, manifest)
}

// Compose discovery finds compose files under data and skips git directories.
func TestDiscoverCompose(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "workspaces", "app"), 0o755))
	assert.NoError(t, os.MkdirAll(filepath.Join(root, ".git"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(root, "workspaces", "app", "compose.yml"), []byte("services: {}\n"), 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(root, ".git", "compose.yml"), []byte("ignored"), 0o644))
	found := backup.DiscoverCompose(root)
	assert.Equal(t, []string{filepath.Join(root, "workspaces", "app", "compose.yml")}, found)
	assert.Nil(t, backup.DiscoverCompose(""))
}

// A backup without data or key directories is refused.
func TestCreateNeedsDirs(t *testing.T) {
	t.Parallel()
	_, err := backup.Create(context.Background(), backup.Options{})
	assert.Error(t, err)
}
