//go:build integration

package storage_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// TestAgentStorage keeps one profile per user, moves the default to the last one set and refuses a harness it does not know.
func TestAgentStorage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	agents := storage.NewAgentStorage(newDB(t))

	_, err := agents.Get(ctx, "u1")
	assert.ErrorIs(t, err, storage.ErrNotFound)
	_, err = agents.Default(ctx)
	assert.ErrorIs(t, err, storage.ErrNotFound)

	first := &model.UserAgentProfile{UserID: "u1", Harness: "claude", Provider: "openrouter", BaseURL: "https://openrouter.ai/api", Model: "m", SystemPrompt: "You triage runs.", DefaultAgent: true}
	assert.NoError(t, agents.Set(ctx, first))
	got, err := agents.Get(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, "openrouter", got.Provider)
	assert.Equal(t, "You triage runs.", got.SystemPrompt)
	assert.NotNil(t, got.CreatedAt)

	second := &model.UserAgentProfile{UserID: "u2", Harness: "opencode", DefaultAgent: true}
	assert.NoError(t, agents.Set(ctx, second))
	got, err = agents.Get(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, false, got.DefaultAgent)
	def, err := agents.Default(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "u2", def.UserID)

	first.DefaultAgent = false
	first.SystemPrompt = "changed"
	assert.NoError(t, agents.Set(ctx, first))
	got, err = agents.Get(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, "changed", got.SystemPrompt)
	assert.Equal(t, "u2", def.UserID)

	list, err := agents.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)

	assert.ErrorIs(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u3", Harness: "nope"}), storage.ErrAgentProfile)
	assert.ErrorIs(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u3", Harness: "claude", Provider: "nope"}), storage.ErrAgentProfile)
	assert.ErrorIs(t, agents.Set(ctx, &model.UserAgentProfile{Harness: "claude"}), storage.ErrAgentProfile)

	assert.NoError(t, agents.Delete(ctx, "u1"))
	_, err = agents.Get(ctx, "u1")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}
