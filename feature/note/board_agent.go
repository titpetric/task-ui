package note

import (
	"context"
)

// agentEnv returns the variables of the agent a run answers as: its user ID,
// harness, endpoint and system prompt, none for a name no user holds.
func (b *Board) agentEnv(ctx context.Context, name string) []string {
	if b.Users == nil || name == "" {
		return nil
	}
	user, err := b.Users.GetByName(ctx, name)
	if err != nil {
		return nil
	}
	env := []string{"TASK_UI_AGENT_USER=" + user.ID}
	if b.Agents == nil {
		return env
	}
	profile, endpoint, err := b.Agents.Effective(ctx, user.ID)
	if err != nil || endpoint == nil {
		return env
	}
	env = append(env, "TASK_UI_AGENT_HARNESS="+endpoint.Harness)
	if profile.SystemPrompt != "" {
		env = append(env, "TASK_UI_AGENT_PROMPT="+profile.SystemPrompt)
	}
	if endpoint.Provider != "" {
		env = append(env, "TASK_UI_AGENT_PROVIDER="+endpoint.Provider)
	}
	if endpoint.BaseURL != "" {
		env = append(env, "TASK_UI_AGENT_BASE_URL="+endpoint.BaseURL)
	}
	if endpoint.Model != "" {
		env = append(env, "TASK_UI_AGENT_MODEL="+endpoint.Model)
	}
	return env
}
