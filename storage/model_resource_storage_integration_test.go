//go:build integration

package storage_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// TestModelResourceAndProfile keeps model endpoints, resolves a profile through its model resource and refuses deleting what is in use.
func TestModelResourceAndProfile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	agents := storage.NewAgentStorage(newDB(t))
	resources := agents.Models

	local := &model.ModelResource{Name: "GPU Qwen", Provider: "openapi", BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder", DefaultResource: true}
	assert.NoError(t, resources.Create(ctx, local))
	assert.NotEmpty(t, local.ID)
	second := &model.ModelResource{Name: "OpenRouter", Provider: "openrouter", Model: "deepseek/deepseek-flash-latest", DefaultResource: true}
	assert.NoError(t, resources.Create(ctx, second))
	got, err := resources.Get(ctx, local.ID)
	assert.NoError(t, err)
	assert.Equal(t, false, got.DefaultResource)
	def, err := resources.Default(ctx)
	assert.NoError(t, err)
	assert.Equal(t, second.ID, def.ID)
	list, err := resources.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)

	assert.ErrorIs(t, resources.Create(ctx, &model.ModelResource{Name: "bad", Provider: "openapi"}), storage.ErrModelResource)
	assert.ErrorIs(t, resources.Create(ctx, &model.ModelResource{Name: "bad", Provider: "nope"}), storage.ErrModelResource)
	assert.ErrorIs(t, resources.Create(ctx, &model.ModelResource{Provider: "openai", BaseURL: "http://x:1"}), storage.ErrModelResource)

	profile := &model.UserAgentProfile{UserID: "u1", Harness: "claude", ModelID: second.ID, SystemPrompt: "You triage runs."}
	assert.NoError(t, agents.Set(ctx, profile))
	_, endpoint, err := agents.Effective(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, "claude", endpoint.Harness)
	assert.Equal(t, "openrouter", endpoint.Provider)
	assert.Equal(t, "deepseek/deepseek-flash-latest", endpoint.Model)
	assert.Equal(t, second.ID, endpoint.ResourceID)

	assert.ErrorIs(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u2", Harness: "claude", ModelID: "missing"}), storage.ErrAgentProfile)
	assert.ErrorIs(t, resources.Delete(ctx, second.ID), storage.ErrModelResource)

	assert.NoError(t, agents.Delete(ctx, "u1"))
	assert.NoError(t, resources.Delete(ctx, second.ID))
	local.Name, local.DefaultResource = "Qwen updated", true
	assert.NoError(t, resources.Update(ctx, local))
	got, err = resources.Get(ctx, local.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Qwen updated", got.Name)
	def, err = resources.Default(ctx)
	assert.NoError(t, err)
	assert.Equal(t, local.ID, def.ID)
	assert.NoError(t, resources.Delete(ctx, local.ID))
}

// TestEffectiveInstanceDefault keeps a profile without a model resource on the instance integrations.
func TestEffectiveInstanceDefault(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	agents := storage.NewAgentStorage(newDB(t))
	assert.NoError(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u1", Harness: "pi"}))
	_, endpoint, err := agents.Effective(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, "pi", endpoint.Harness)
	assert.Equal(t, "", endpoint.Provider)
	assert.Equal(t, "", endpoint.Model)
	assert.Equal(t, "", endpoint.ResourceID)
	_, _, err = agents.Effective(ctx, "missing")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

// A profile without a model resource takes the default resource, and a run without an agent takes the default agent's harness or the default resource.
func TestEffectiveDefaultResource(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	agents := storage.NewAgentStorage(newDB(t))
	resource := &model.ModelResource{Name: "default", Provider: "openai", BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder", DefaultResource: true}
	assert.NoError(t, agents.Models.Create(ctx, resource))
	assert.NoError(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u1", Harness: "opencode", DefaultAgent: true}))

	_, endpoint, err := agents.Effective(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, "opencode", endpoint.Harness)
	assert.Equal(t, "openai", endpoint.Provider)
	assert.Equal(t, resource.ID, endpoint.ResourceID)

	userID, endpoint, err := agents.DefaultEndpoint(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "u1", userID)
	assert.Equal(t, "opencode", endpoint.Harness)
	assert.Equal(t, "qwen3-coder", endpoint.Model)

	assert.NoError(t, agents.Delete(ctx, "u1"))
	userID, endpoint, err = agents.DefaultEndpoint(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "", userID)
	assert.Equal(t, "claude", endpoint.Harness)
	assert.Equal(t, resource.ID, endpoint.ResourceID)
}
