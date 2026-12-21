package runner

import (
	"context"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/internal/agentcfg"
)

// agentEndpoint returns the agent user and endpoint a run uses: a pinned harness and resource, its named agent, else the default agent or resource.
func (m *Manager) agentEndpoint(ctx context.Context, env []string) (string, *agentcfg.Endpoint) {
	if harness := envLast(env, agentcfg.EnvHarnessPin); harness != "" {
		endpoint := &agentcfg.Endpoint{Harness: harness}
		if m.opts.Agents != nil && m.opts.Agents.Models != nil {
			if id := envLast(env, agentcfg.EnvModelID); id != "" {
				if resource, err := m.opts.Agents.Models.Get(ctx, id); err == nil {
					endpoint.Provider = resource.Provider
					endpoint.BaseURL = resource.BaseURL
					endpoint.Model = resource.Model
					endpoint.ResourceID = resource.ID
				}
			}
		}
		return "", endpoint
	}
	if m.opts.Agents == nil {
		return "", nil
	}
	if userID := envLast(env, "TASK_UI_AGENT_USER"); userID != "" {
		_, endpoint, err := m.opts.Agents.Effective(ctx, userID)
		if err != nil {
			return userID, nil
		}
		return userID, endpoint
	}
	userID, endpoint, err := m.opts.Agents.DefaultEndpoint(ctx)
	if err != nil {
		return "", nil
	}
	return userID, endpoint
}

// agentEnv returns the endpoint variables of the agent a run uses: its harness, provider address, model and key.
func (m *Manager) agentEnv(ctx context.Context, env []string) map[string]string {
	userID, endpoint := m.agentEndpoint(ctx, env)
	if endpoint == nil {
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
	vars := map[string]string{}
	if apiURL, token := envLast(env, "TASK_UI_API"), envLast(env, "TASK_UI_AGENT_PROXY_TOKEN"); apiURL != "" && token != "" && endpoint.Provider != "" && endpoint.Model != "" {
		vars = agentcfg.ProxyEnv(*endpoint, apiURL, token)
	} else {
		vars = agentcfg.Env(*endpoint)
	}
	if endpoint.Harness != "" && m.opts.Agents.Harnesses != nil {
		if def, err := m.opts.Agents.Harnesses.Get(ctx, endpoint.Harness); err == nil {
			vars["TASK_UI_HARNESS_COMMAND"] = def.Command
			vars["TASK_UI_HARNESS_ARGS"] = def.Args
			vars["TASK_UI_HARNESS_START_ARGS"] = def.StartArgs
			vars["TASK_UI_HARNESS_RESUME_ARGS"] = def.ResumeArgs
		}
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

// tokenEnv mints the access token an agent user's model proxy uses, for the named agent, else the default agent.
func (m *Manager) tokenEnv(ctx context.Context, env []string) ([]string, func(), error) {
	none := func() {}
	if m.opts.IssueToken == nil {
		return nil, none, nil
	}
	userID, endpoint := m.agentEndpoint(ctx, env)
	if userID == "" || endpoint == nil || endpoint.Provider == "" || endpoint.Model == "" {
		return nil, none, nil
	}
	thread := envLast(env, "TASK_UI_PROMPT_THREAD")
	if thread == "" {
		thread = envLast(env, "TASK_UI_NOTE_ID")
	}
	token, revoke, err := m.opts.IssueToken(userID, thread)
	if err != nil {
		return nil, none, err
	}
	return []string{"TASK_UI_AGENT_PROXY_TOKEN=" + token}, revoke, nil
}
