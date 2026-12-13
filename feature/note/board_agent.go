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
	profile, err := b.Agents.Get(ctx, user.ID)
	if err != nil {
		return env
	}
	env = append(env, "TASK_UI_AGENT_HARNESS="+profile.Harness)
	if profile.SystemPrompt != "" {
		env = append(env, "TASK_UI_AGENT_PROMPT="+profile.SystemPrompt)
	}
	if profile.Provider != "" {
		env = append(env, "TASK_UI_AGENT_PROVIDER="+profile.Provider)
	}
	if profile.BaseURL != "" {
		env = append(env, "TASK_UI_AGENT_BASE_URL="+profile.BaseURL)
	}
	if profile.Model != "" {
		env = append(env, "TASK_UI_AGENT_MODEL="+profile.Model)
	}
	return env
}
