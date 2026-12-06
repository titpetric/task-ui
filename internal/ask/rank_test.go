package ask_test

import (
	"testing"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// Rank puts the chunk that shares the question's words first, drops an unrelated one and keeps the limit.
func TestRank(t *testing.T) {
	t.Parallel()
	rows := []storage.AskChunkRow{
		{Path: "bread.md", Text: "Bake the bread.", Start: 4, IngestedAt: "2026-12-05T10:00:00Z", Vec: ask.Embed("bake the bread")},
		{Path: "deploy.md", Text: "Deploy the site with atkins.", Start: 1, IngestedAt: "2026-12-05T10:00:00Z", Vec: ask.Embed("deploy the site with atkins")},
	}
	hits := ask.Rank("deploy the site", rows, 5)
	assert.Len(t, hits, 1)
	assert.Equal(t, "deploy.md", hits[0].Path)
	assert.Equal(t, 1, hits[0].Line)
	assert.Equal(t, "2026-12-05T10:00:00Z", hits[0].IngestedAt)

	hits = ask.Rank("deploy", rows, 1)
	assert.Len(t, hits, 1)
	assert.Equal(t, "deploy.md", hits[0].Path)

	hits = ask.Rank("kubernetes", rows, 5)
	assert.Len(t, hits, 0, "no shared word, no support")
}

// Rank folds endings both ways and puts the chunk that shares both terms first.
func TestRankTerms(t *testing.T) {
	t.Parallel()
	rows := []storage.AskChunkRow{
		{Path: "deploy.md", Text: "deploy the site, then deploy again", Start: 1},
		{Path: "tree.md", Text: "the workspace tree holds every checkout", Start: 2},
		{Path: "both.md", Text: "deploying a workspace moves it under tree", Start: 3},
	}
	hits := ask.Rank("deploying workspaces", rows, 2)
	assert.Len(t, hits, 2)
	assert.Equal(t, "both.md", hits[0].Path)
}
