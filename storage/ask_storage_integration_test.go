//go:build integration

package storage_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// openAsk returns an ask store over a database of its own.
func openAsk(t *testing.T) *storage.AskStorage {
	t.Helper()
	store, err := storage.OpenAsk(context.Background(), filepath.Join(t.TempDir(), "index", "ask.db"), ask.Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	return store
}

// A document written is a document and its chunks that read back, with its symbols and their refs.
func TestAskStorage_Replace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openAsk(t)
	chunks := []storage.AskChunk{
		{Ordinal: 0, Text: "Deploy", Start: 1, End: 3, Vec: []byte{1, 0, 0, 0}},
		{Ordinal: 1, Text: "Roll back", Start: 5, End: 8, Vec: []byte{0, 1, 0, 0}},
	}
	symbols := []storage.AskSymbol{
		{Name: "Deploy", Kind: "func", File: "deploy.go", Line: 3, Signature: "func Deploy()", Refs: []string{"Rollback"}},
		{Name: "Rollback", Kind: "func", File: "deploy.go", Line: 9, Signature: "func Rollback()"},
	}
	root, err := store.UpsertRoot(ctx, "malta", "", "malta/agent-data")
	assert.NoError(t, err)
	assert.NoError(t, store.Replace(ctx, "malta/agent-data/deploy.md", root, "hash1", "2026-12-05T10:00:00Z", 2, chunks, symbols))
	assert.NoError(t, store.ResolveRefs(ctx))

	docs, err := store.Docs(ctx)
	assert.NoError(t, err)
	assert.Equal(t, map[string]storage.AskDoc{"malta/agent-data/deploy.md": {Hash: "hash1", Chunker: 2}}, docs)

	rows, err := store.Chunks(ctx)
	assert.NoError(t, err)
	assert.Len(t, rows, 2)
	assert.Equal(t, "malta", rows[0].Workspace)
	assert.Equal(t, "malta/agent-data", rows[0].Prefix)
	assert.Equal(t, "malta/agent-data/deploy.md", rows[0].Path)
	assert.Equal(t, "2026-12-05T10:00:00Z", rows[0].IngestedAt)
	assert.Equal(t, 1, rows[0].Start)

	stats, err := store.Stats(ctx)
	assert.NoError(t, err)
	assert.Equal(t, storage.AskStats{Documents: 1, Chunks: 2, Symbols: 2, Refs: 1}, stats)
}

// Writing a path again replaces the chunks and symbols it held, and a later ingest time wins.
func TestAskStorage_ReplaceAgain(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openAsk(t)
	root, err := store.UpsertRoot(ctx, "", "", "")
	assert.NoError(t, err)
	assert.NoError(t, store.Replace(ctx, "a.md", root, "one", "2026-12-05T10:00:00Z", 2, []storage.AskChunk{{Text: "old"}}, nil))
	assert.NoError(t, store.Replace(ctx, "a.md", root, "two", "2026-12-05T11:00:00Z", 2, []storage.AskChunk{{Text: "new"}}, nil))

	docs, err := store.Docs(ctx)
	assert.NoError(t, err)
	assert.Equal(t, map[string]storage.AskDoc{"a.md": {Hash: "two", Chunker: 2}}, docs)
	rows, err := store.Chunks(ctx)
	assert.NoError(t, err)
	assert.Len(t, rows, 1)
	assert.Equal(t, "new", rows[0].Text)
	assert.Equal(t, "2026-12-05T11:00:00Z", rows[0].IngestedAt)

	assert.NoError(t, store.Remove(ctx, "a.md"))
	docs, err = store.Docs(ctx)
	assert.NoError(t, err)
	assert.Len(t, docs, 0)
	rows, err = store.Chunks(ctx)
	assert.NoError(t, err)
	assert.Len(t, rows, 0)
}
