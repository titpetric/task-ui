//go:build integration

package storage_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// openMemory returns a memory store over a database of its own.
func openMemory(t *testing.T) *storage.MemoryStorage {
	t.Helper()
	store, err := storage.OpenMemory(context.Background(), filepath.Join(t.TempDir(), "memory", "memory.db"))
	assert.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	return store
}

// A point written is a point a question finds, best first, and a question with no word of it finds nothing.
func TestMemoryStorage_AddAsk(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openMemory(t)
	point, err := store.Add(ctx, storage.MemoryPoint{
		Scope: "workspace", WorkspaceID: "malta", Kind: "faq",
		Question: "How do I deploy the site?", Answer: "Run atkins deploy in the workspace.",
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, point.ID)
	assert.NotEmpty(t, point.CreatedAt)

	found, err := store.Ask(ctx, "deploy", 5)
	assert.NoError(t, err)
	assert.Len(t, found, 1)
	assert.Equal(t, "How do I deploy the site?", found[0].Question)
	assert.Equal(t, "malta", found[0].WorkspaceID)

	found, err = store.Ask(ctx, "kubernetes", 5)
	assert.NoError(t, err)
	assert.Len(t, found, 0)
	found, err = store.Ask(ctx, "", 5)
	assert.NoError(t, err)
	assert.Len(t, found, 0, "a question with no word asks nothing")
}

// A link names the relation of two points, and each point sees the other one link away.
func TestMemoryStorage_LinkRelated(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openMemory(t)
	first, err := store.Add(ctx, storage.MemoryPoint{Kind: "fact", Question: "Where is the data?", Answer: "Under /data."})
	assert.NoError(t, err)
	second, err := store.Add(ctx, storage.MemoryPoint{Kind: "procedure", Question: "How do I back it up?", Answer: "Copy it."})
	assert.NoError(t, err)
	assert.NoError(t, store.Link(ctx, first.ID, "needs", second.ID))

	point, links, err := store.Show(ctx, first.ID)
	assert.NoError(t, err)
	assert.Equal(t, first.ID, point.ID)
	assert.Equal(t, []storage.MemoryLink{{From: first.ID, Rel: "needs", To: second.ID}}, links)

	related, err := store.Related(ctx, second.ID)
	assert.NoError(t, err)
	assert.Len(t, related, 1)
	assert.Equal(t, first.ID, related[0].ID)

	_, _, err = store.Show(ctx, "missing")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

// A superseded point answers no question, and the point that replaced it keeps its link.
func TestMemoryStorage_Supersede(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openMemory(t)
	old, err := store.Add(ctx, storage.MemoryPoint{Kind: "decision", Question: "Deploy with rsync?", Answer: "Yes, rsync."})
	assert.NoError(t, err)
	next, err := store.Add(ctx, storage.MemoryPoint{Kind: "decision", Question: "Deploy with rsync?", Answer: "No, atkins deploy."})
	assert.NoError(t, err)
	assert.NoError(t, store.Supersede(ctx, old.ID, next.ID))

	found, err := store.Ask(ctx, "deploy rsync", 5)
	assert.NoError(t, err)
	assert.Len(t, found, 1)
	assert.Equal(t, next.ID, found[0].ID)

	point, _, err := store.Show(ctx, old.ID)
	assert.NoError(t, err)
	assert.Equal(t, next.ID, point.SupersededBy)
}
