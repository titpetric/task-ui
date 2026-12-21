//go:build integration

package modelenv_test

import (
	"context"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/modelenv"
	"github.com/titpetric/task-ui/storage"
)

// The default model resource signs Claude Code in for task-ui's own asks, even when the default agent names another harness.
func TestClaudeDefault(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	defer db.Close()

	agents := storage.NewAgentStorage(db)
	env, err := modelenv.Claude(ctx, agents, nil)
	assert.NoError(t, err)
	assert.False(t, modelenv.SignedIn(env))
	assert.False(t, modelenv.Configured(ctx, agents, nil))

	resource := &model.ModelResource{Name: "default", Provider: "openai", BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder", DefaultResource: true}
	assert.NoError(t, agents.Models.Create(ctx, resource))
	env, err = modelenv.Claude(ctx, agents, nil)
	assert.NoError(t, err)
	assert.True(t, modelenv.SignedIn(env))
	assert.Equal(t, "http://gpu:8080/v1", env["ANTHROPIC_BASE_URL"])
	assert.Equal(t, "qwen3-coder", env["ANTHROPIC_MODEL"])
	assert.Equal(t, "local", env["ANTHROPIC_AUTH_TOKEN"])

	assert.NoError(t, agents.Set(ctx, &model.UserAgentProfile{UserID: "u1", Harness: "opencode", DefaultAgent: true}))
	env, err = modelenv.Claude(ctx, agents, nil)
	assert.NoError(t, err)
	assert.Equal(t, "qwen3-coder", env["ANTHROPIC_MODEL"])
}
