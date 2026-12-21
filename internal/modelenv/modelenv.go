// Package modelenv resolves the default model environment for task-ui's own Claude asks.
package modelenv

import (
	"context"
	"errors"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/internal/agentcfg"
	"github.com/titpetric/task-ui/storage"
)

// Keys reads an encrypted secret, as feature/secret.Store does.
type Keys interface {
	Get(ctx context.Context, key model.Secret) (*model.Secret, error)
}

// Claude returns the environment of the default model resource for Claude Code, none when no model is configured.
func Claude(ctx context.Context, agents *storage.AgentStorage, keys Keys) (map[string]string, error) {
	if agents == nil {
		return nil, nil
	}
	userID, endpoint, err := agents.DefaultEndpoint(ctx)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if endpoint == nil || endpoint.Provider == "" {
		return nil, nil
	}
	resolved := *endpoint
	resolved.Harness = "claude"
	if keys != nil {
		scope := integration.AgentScope(userID)
		if resolved.ResourceID != "" {
			scope = integration.ModelScope(resolved.ResourceID)
		}
		if key, err := keys.Get(ctx, model.Secret{Scope: scope, Name: integration.AgentKeyName}); err == nil && key.Content != "" {
			resolved.Key = key.Content
		}
	}
	return agentcfg.Env(resolved), nil
}

// SignedIn reports whether env signs Claude Code in.
func SignedIn(env map[string]string) bool {
	return env["CLAUDE_CODE_OAUTH_TOKEN"] != "" || (env["ANTHROPIC_AUTH_TOKEN"] != "" && env["ANTHROPIC_BASE_URL"] != "")
}

// Configured reports whether a default model resource signs Claude Code in.
func Configured(ctx context.Context, agents *storage.AgentStorage, keys Keys) bool {
	env, err := Claude(ctx, agents, keys)
	return err == nil && SignedIn(env)
}
