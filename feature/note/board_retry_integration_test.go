//go:build integration

package note_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A note's thread retries the Notes agent that answered it, though the thread holds no workspace or directory.
func TestBoard_RetryNote(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, notes, people := newBoard(t)

	thread, err := board.Post(ctx, people["ops"], "", "@claude update the weather job")
	assert.NoError(t, err)

	again, err := board.RetryNote(ctx, people["ops"], thread, "claude")
	assert.NoError(t, err)
	assert.Equal(t, "claude", again.UserName)
	assert.Equal(t, "claude", again.Agent)
	assert.Equal(t, "", again.WorkspaceID)

	saved, err := notes.Get(ctx, again.ID)
	assert.NoError(t, err)
	assert.Equal(t, "claude", saved.UserName)
}
