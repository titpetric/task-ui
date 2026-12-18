package api

import (
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// TestAgentRequest applies a profile and refuses a prompt too long, a base URL without a host and a default on a user who is not an agent.
func TestAgentRequest(t *testing.T) {
	t.Parallel()
	agent := &model.User{AgentReply: true, Mcp: true}
	plain := &model.User{}

	profile := &model.UserAgentProfile{UserID: "u1"}
	req := &agentRequest{Harness: " ", Provider: "openrouter", BaseURL: "https://openrouter.ai/api", Model: "m", ComboID: " c1 ", SystemPrompt: " You triage runs. ", Default: boolp(true)}
	assert.NoError(t, req.apply(profile, agent))
	assert.Equal(t, "claude", profile.Harness)
	assert.Equal(t, "c1", profile.ComboID)
	assert.Equal(t, "You triage runs.", profile.SystemPrompt)
	assert.Equal(t, true, profile.DefaultAgent)

	assert.Error(t, (&agentRequest{Default: boolp(true)}).apply(&model.UserAgentProfile{}, plain))
	assert.Error(t, (&agentRequest{Provider: "openai", BaseURL: "127.0.0.1:8080"}).apply(&model.UserAgentProfile{}, agent))
	assert.Error(t, (&agentRequest{SystemPrompt: strings.Repeat("x", agentPromptLimit+1)}).apply(&model.UserAgentProfile{}, agent))
}

// boolp returns a pointer to v.
func boolp(v bool) *bool {
	return &v
}
