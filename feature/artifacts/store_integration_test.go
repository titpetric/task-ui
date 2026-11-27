//go:build integration

package artifactstore

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// storeFiles writes the files an ingest copies, by their path.
func storeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	src := t.TempDir()
	for name, body := range files {
		target := filepath.Join(src, filepath.FromSlash(name))
		assert.NoError(t, os.MkdirAll(filepath.Dir(target), 0o755))
		assert.NoError(t, os.WriteFile(target, []byte(body), 0o644))
	}
	return src
}

// An ingest commits the files, and its callback sees the commit before the history can move.
func TestStore_IngestThen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree")}
	var seen string
	commit, err := store.IngestThen(ctx, storeFiles(t, map[string]string{"one.txt": "one"}), "one", "ann", func(head string) error {
		seen = head
		return nil
	})
	assert.NoError(t, err)
	assert.NotEqual(t, "", commit)
	assert.Equal(t, commit, seen)

	body, err := store.Show(ctx, commit, "one.txt")
	assert.NoError(t, err)
	assert.Equal(t, "one", string(body))
}

// An ingest of the same files answers the commit already there.
func TestStore_Ingest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree")}
	src := storeFiles(t, map[string]string{"one.txt": "one"})
	first, err := store.Ingest(ctx, src, "one", "ann")
	assert.NoError(t, err)
	again, err := store.Ingest(ctx, src, "one", "ann")
	assert.NoError(t, err)
	assert.Equal(t, first, again)
}

// A file and a directory come out of the tree, and the directory leaves no pathspec behind.
func TestStore_Remove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree")}
	src := storeFiles(t, map[string]string{"one.txt": "one", "dir/two.txt": "two"})
	commit, err := store.Ingest(ctx, src, "two", "ann")
	assert.NoError(t, err)

	file, err := store.Remove(ctx, "one.txt", "ann")
	assert.NoError(t, err)
	assert.NotEqual(t, commit, file)
	_, err = store.Show(ctx, file, "one.txt")
	assert.ErrorIs(t, err, ErrNotFound)

	dir, err := store.Remove(ctx, "dir", "ann")
	assert.NoError(t, err)
	assert.NotEqual(t, file, dir)
	assert.Len(t, store.List(""), 0, "the directory and the file are gone")

	_, err = store.Remove(ctx, "dir", "ann")
	assert.ErrorIs(t, err, ErrNotFound)
}

// SquashThen flattens the history once it holds more commits than Keep, and calls then with the new head.
func TestStore_SquashThen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree"), Keep: 1}
	_, err := store.Ingest(ctx, storeFiles(t, map[string]string{"one.txt": "one"}), "one", "ann")
	assert.NoError(t, err)
	_, err = store.Ingest(ctx, storeFiles(t, map[string]string{"two.txt": "two"}), "two", "ann")
	assert.NoError(t, err)

	var seen string
	head, err := store.SquashThen(ctx, func(commit string) error {
		seen = commit
		return nil
	})
	assert.NoError(t, err)
	assert.Equal(t, head, seen)
	commits, err := store.Commits(ctx)
	assert.NoError(t, err)
	assert.Len(t, commits, 1)
}

// Squash keeps a history within Keep as it is.
func TestStore_Squash(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree"), Keep: 1}
	_, err := store.Ingest(ctx, storeFiles(t, map[string]string{"one.txt": "one"}), "one", "ann")
	assert.NoError(t, err)
	head, err := store.Squash(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "", head, "one commit is within Keep")
}

// List returns a directory's entries and leaves the repository out.
func TestStore_List(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree")}
	_, err := store.Ingest(ctx, storeFiles(t, map[string]string{"one.txt": "one", "dir/two.txt": "two"}), "two", "ann")
	assert.NoError(t, err)
	names := []string{}
	for _, item := range store.List("") {
		names = append(names, item.Name)
	}
	assert.Equal(t, []string{"dir", "one.txt"}, names)
}

// Empty removes the tree and the history, and the next ingest starts over.
func TestStore_Empty(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree")}
	_, err := store.Ingest(ctx, storeFiles(t, map[string]string{"one.txt": "one"}), "one", "ann")
	assert.NoError(t, err)
	assert.NoError(t, store.Empty())
	assert.False(t, store.exists())
	_, err = store.Show(ctx, "0000000", "one.txt")
	assert.ErrorIs(t, err, ErrNotFound)
}
