package runner

import (
	"context"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/internal/agentcfg"
)

// agentEnv returns the endpoint variables of the agent a run answers as: its
// harness, its provider's address and model, and its key.
func (m *Manager) agentEnv(ctx context.Context, env []string) map[string]string {
	if m.opts.Agents == nil {
		return nil
	}
	userID := envLast(env, "TASK_UI_AGENT_USER")
	if userID == "" {
		return nil
	}
	_, endpoint, err := m.opts.Agents.Effective(ctx, userID)
	if err != nil {
		return nil
	}
	if m.opts.Secrets != nil && endpoint.Provider != "" {
		scope := integration.AgentScope(userID)
		if endpoint.ResourceID != "" {
			scope = integration.ModelScope(endpoint.ResourceID)
		}
		if key, err := m.opts.Secrets.Get(ctx, model.Secret{Scope: scope, Name: integration.AgentKeyName}); err == nil && key.Content != "" {
			endpoint.Key = key.Content
		}
	}
	return agentcfg.Env(*endpoint)
}

// envLast returns the last value of a name in an environment list.
func envLast(env []string, name string) string {
	value := ""
	for _, entry := range env {
		if key, found, ok := strings.Cut(entry, "="); ok && key == name {
			value = found
		}
	}
	return value
}
