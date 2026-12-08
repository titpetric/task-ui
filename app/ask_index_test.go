package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
)

// A workspace with agent-data gets an index, and one without a directory is left unindexed.
func TestTriggerAskIndexes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root := t.TempDir()
	docs := filepath.Join(folder.AgentDataDir(root, "titpetric"), "docs")
	assert.NoError(t, os.MkdirAll(docs, 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(docs, "notes.md"), []byte("# Notes\n\nThe checkouts live under tree.\n"), 0o644))
	project := filepath.Join(folder.TreeDir(root, "titpetric"), "deploy")
	assert.NoError(t, os.MkdirAll(filepath.Join(project, "tree"), 0o755))
	assert.NoError(t, os.MkdirAll(filepath.Join(project, "agent-data"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(project, "tree", "README.md"), []byte("# Deploy\n\nShip it with docker.\n"), 0o644))
	assert.False(t, askIndexed(root, "titpetric"))
	assert.False(t, askIndexed(root, "nowhere"))

	triggerAskIndexes(ctx, root, []string{"titpetric", "nowhere"})

	assert.True(t, askIndexed(root, "titpetric"))
	assert.False(t, askIndexed(root, "nowhere"), "no agent-data, no index")

	stats, err := buildAsk(ctx, root, "titpetric")
	assert.NoError(t, err)
	assert.Equal(t, 2, stats.Files, "the context and the project's checkout")
	assert.Equal(t, 0, stats.Changed, "the second build reads the same files")
}
