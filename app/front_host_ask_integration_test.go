//go:build integration

package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
)

// Ask answers from the workspace's index, names the gap for no match, and answers nothing without an index or a question.
func TestFrontHost_Ask(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root := t.TempDir()
	checkout := t.TempDir()
	assert.NoError(t, os.MkdirAll(filepath.Join(checkout, "docs"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(checkout, "docs", "deploy.md"),
		[]byte("# Deploy\n\nRun atkins deploy to ship the site.\n"), 0o644))
	home := folder.AgentDataDir(root, "malta")
	_, err := ask.Index(ctx, checkout, filepath.Join(home, "index", "ask.db"))
	assert.NoError(t, err)

	host := &FrontHost{Root: root}
	hits := host.Ask(ctx, "malta", "deploy the site", 5)
	assert.Greater(t, len(hits), 0)
	assert.Equal(t, "docs/deploy.md", hits[0].Path)
	assert.NotEmpty(t, hits[0].IngestedAt)

	assert.Len(t, host.Ask(ctx, "malta", "kubernetes", 5), 0, "no shared word, no answer")
	assert.Len(t, host.Ask(ctx, "malta", "", 5), 0, "no question, no answer")
	assert.Len(t, host.Ask(ctx, "nowhere", "deploy", 5), 0, "no index, no answer")
}

// A workspace without an index has none, and the build makes one that answers.
func TestFrontHost_BuildAskIndex(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root := t.TempDir()
	host := &FrontHost{Root: root}
	assert.False(t, host.AskIndexed(ctx, "titpetric"))
	assert.False(t, host.AskIndexed(ctx, ""))

	docs := filepath.Join(folder.AgentDataDir(root, "titpetric"), "docs")
	assert.NoError(t, os.MkdirAll(docs, 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(docs, "deploy.md"),
		[]byte("# Deploy\n\nRun atkins deploy to ship the site.\n"), 0o644))
	assert.False(t, host.AskIndexed(ctx, "titpetric"), "agent-data alone is no index")

	stats, err := host.BuildAskIndex(ctx, "titpetric")
	assert.NoError(t, err)
	assert.Equal(t, 1, stats.Files)
	assert.True(t, host.AskIndexed(ctx, "titpetric"))

	hits := host.Ask(ctx, "titpetric", "deploy the site", 5)
	assert.Greater(t, len(hits), 0)
	assert.Equal(t, "titpetric/agent-data/docs/deploy.md", hits[0].Path)
}

// A build of a workspace with no agent-data fails, and leaves no index behind.
func TestFrontHost_AskIndexed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	host := &FrontHost{Root: t.TempDir()}

	_, err := host.BuildAskIndex(ctx, "nowhere")
	assert.Error(t, err)
	assert.False(t, host.AskIndexed(ctx, "nowhere"))
}
