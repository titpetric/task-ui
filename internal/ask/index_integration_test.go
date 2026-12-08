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

// An index over a workspace's context and a project's checkout names the root of every hit.
func TestIndexRoots(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	home, project := t.TempDir(), t.TempDir()
	db := filepath.Join(t.TempDir(), "index", "ask.db")
	writeCheckout(t, home, map[string]string{"AGENTS.md": "Deploy the workspace with atkins.\n"})
	writeCheckout(t, project, map[string]string{"README.md": "Deploy the project with docker.\n"})
	roots := []ask.Root{
		{Workspace: "malta", Prefix: "malta/agent-data", Dir: home},
		{Workspace: "malta", Project: "deploy", Prefix: "malta/deploy", Dir: project},
	}
	stats, err := ask.IndexRoots(ctx, roots, db)
	assert.NoError(t, err)
	assert.Equal(t, 2, stats.Changed)

	store, err := storage.OpenAsk(ctx, db, ask.Migrations())
	assert.NoError(t, err)
	defer store.Close()
	rows, err := store.Chunks(ctx)
	assert.NoError(t, err)

	hits := ask.Rank("workspace atkins", rows, 5)
	assert.Greater(t, len(hits), 0)
	assert.Equal(t, "malta/agent-data/AGENTS.md", hits[0].Path)
	assert.Equal(t, "malta", hits[0].Workspace)
	assert.Equal(t, "", hits[0].Project)

	hits = ask.Rank("project docker", rows, 5)
	assert.Greater(t, len(hits), 0)
	assert.Equal(t, "malta/deploy/README.md", hits[0].Path)
	assert.Equal(t, "deploy", hits[0].Project)
}
