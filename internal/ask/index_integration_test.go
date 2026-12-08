//go:build integration

package ask_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// writeCheckout writes the files of a checkout under dir, making the directories they need.
func writeCheckout(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		assert.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		assert.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	}
}

// An index reads the checkout's docs and code, reindexes only what changed, and drops a file that is gone.
func TestIndex(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	checkout, db := t.TempDir(), filepath.Join(t.TempDir(), "index", "ask.db")
	writeCheckout(t, checkout, map[string]string{
		"docs/deploy.md": "# Deploy\nRun atkins deploy to ship the site.\n",
		"deploy.go":      "package x\n\n// Deploy ships the site.\nfunc Deploy() { Helper() }\n\n// Helper helps.\nfunc Helper() {}\n",
	})

	stats, err := ask.Index(ctx, checkout, db)
	assert.NoError(t, err)
	assert.Equal(t, 2, stats.Files)
	assert.Equal(t, 2, stats.Changed)
	assert.Greater(t, stats.Chunks, 0)
	assert.Greater(t, stats.Symbols, 0)
	assert.Equal(t, 0, stats.Removed)

	stats, err = ask.Index(ctx, checkout, db)
	assert.NoError(t, err)
	assert.Equal(t, 2, stats.Files)
	assert.Equal(t, 0, stats.Changed, "an unchanged checkout writes nothing")
	assert.Equal(t, 0, stats.Chunks)

	store, err := storage.OpenAsk(ctx, db, ask.Migrations())
	assert.NoError(t, err)
	defer store.Close()
	rows, err := store.Chunks(ctx)
	assert.NoError(t, err)
	hits := ask.Rank("atkins deploy", rows, 5)
	assert.Greater(t, len(hits), 0)
	assert.Equal(t, "docs/deploy.md", hits[0].Path)
	assert.NotEmpty(t, hits[0].IngestedAt)

	writeCheckout(t, checkout, map[string]string{"docs/deploy.md": "# Deploy\nRun atkins deploy to ship the site, twice.\n"})
	assert.NoError(t, os.Remove(filepath.Join(checkout, "deploy.go")))
	stats, err = ask.Index(ctx, checkout, db)
	assert.NoError(t, err)
	assert.Equal(t, 1, stats.Changed)
	assert.Equal(t, 1, stats.Removed)
	docs, err := store.Docs(ctx)
	assert.NoError(t, err)
	assert.Len(t, docs, 1)
}
