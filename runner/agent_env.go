package runner

import (
	"context"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration"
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
	profile, err := m.opts.Agents.Get(ctx, userID)
	if err != nil {
		return nil
	}
	vars := map[string]string{"TASK_UI_HARNESS": profile.Harness}
	if profile.Provider == "" {
		return vars
	}
	vars["CLAUDE_CODE_OAUTH_TOKEN"] = ""
	if profile.BaseURL != "" {
		vars["ANTHROPIC_BASE_URL"] = profile.BaseURL
	}
	if profile.Model != "" {
		vars["ANTHROPIC_MODEL"] = profile.Model
	}
	if m.opts.Secrets != nil {
		key, err := m.opts.Secrets.Get(ctx, model.Secret{Scope: integration.AgentScope(userID), Name: integration.AgentKeyName})
		if err == nil && key.Content != "" {
			vars["ANTHROPIC_AUTH_TOKEN"] = key.Content
		}
	}
	if profile.Provider == "openai" && vars["ANTHROPIC_AUTH_TOKEN"] == "" {
		vars["ANTHROPIC_AUTH_TOKEN"] = "local"
	}
	return vars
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
