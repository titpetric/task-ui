//go:build integration

package storage_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// TestModelResourceAndCombos keeps model endpoints and harness pairs, resolves a profile through its combo and refuses deleting what is in use.
func TestModelResourceAndCombos(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	agents := storage.NewAgentStorage(newDB(t))
	resources := agents.Models
	combos := agents.Combos

	local := &model.ModelResource{Name: "GPU Qwen", Provider: "openapi", BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder", DefaultResource: true}
	assert.NoError(t, resources.Create(ctx, local))
	assert.NotEmpty(t, local.ID)
	second := &model.ModelResource{Name: "OpenRouter", Provider: "openrouter", Model: "deepseek/deepseek-v4.1-flash-1017", DefaultResource: true}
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

	combo := &model.HarnessModel{Name: "Claude on OpenRouter", Harness: "claude", ModelID: second.ID, DefaultCombo: true}
	assert.NoError(t, combos.Create(ctx, combo))
	assert.NotEmpty(t, combo.ID)
	assert.ErrorIs(t, combos.Create(ctx, &model.HarnessModel{Name: "bad", Harness: "nope", ModelID: second.ID}), storage.ErrHarnessModel)
	assert.ErrorIs(t, combos.Create(ctx, &model.HarnessModel{Name: "bad", Harness: "claude", ModelID: "missing"}), storage.ErrHarnessModel)

	profile := &model.UserAgentProfile{UserID: "u1", Harness: "claude", ComboID: combo.ID, SystemPrompt: "You triage runs."}
	assert.NoError(t, agents.Set(ctx, profile))
	_, endpoint, err := agents.Effective(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, "claude", endpoint.Harness)
	assert.Equal(t, "openrouter", endpoint.Provider)
	assert.Equal(t, "deepseek/deepseek-v4.1-flash-1017", endpoint.Model)
	assert.Equal(t, second.ID, endpoint.ResourceID)

	assert.ErrorIs(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u2", Harness: "claude", ComboID: "missing"}), storage.ErrAgentProfile)
	assert.ErrorIs(t, combos.Delete(ctx, combo.ID), storage.ErrHarnessModel)

	assert.NoError(t, agents.Delete(ctx, "u1"))
	assert.NoError(t, combos.Delete(ctx, combo.ID))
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

// TestEffectiveInline keeps a profile without a combo on its own endpoint fields.
func TestEffectiveInline(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	agents := storage.NewAgentStorage(newDB(t))
	assert.NoError(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u1", Harness: "pi", Provider: "openai", BaseURL: "http://gpu:8080/v1", Model: "qwen4"}))
	_, endpoint, err := agents.Effective(ctx, "u1")
	assert.NoError(t, err)
	assert.Equal(t, "pi", endpoint.Harness)
	assert.Equal(t, "openai", endpoint.Provider)
	assert.Equal(t, "qwen4", endpoint.Model)
	assert.Equal(t, "", endpoint.ResourceID)
	_, _, err = agents.Effective(ctx, "missing")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}
