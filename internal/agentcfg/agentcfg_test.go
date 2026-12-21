package agentcfg

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestEnv maps an endpoint to harness, model and provider variables for Claude and OpenAI-compatible harnesses.
func TestEnv(t *testing.T) {
	t.Parallel()
	assert.Len(t, Env(Endpoint{Harness: "claude"}), 1)
	openrouter := Env(Endpoint{Harness: "claude", Provider: ProviderOpenRouter, Model: "deepseek/deepseek-v4.1-flash-1214"})
	assert.Equal(t, "https://openrouter.ai/api/v1", openrouter["ANTHROPIC_BASE_URL"])
	assert.Equal(t, "deepseek/deepseek-v4.1-flash-1214", openrouter["ANTHROPIC_MODEL"])
	assert.Equal(t, "deepseek/deepseek-v4.1-flash-1214", openrouter["ANTHROPIC_DEFAULT_SONNET_MODEL"])
	assert.Equal(t, "deepseek/deepseek-v4.1-flash-1214", openrouter["CLAUDE_CODE_SUBAGENT_MODEL"])
	assert.Equal(t, "1", openrouter["CLAUDE_CODE_ENABLE_GATEWAY_MODEL_DISCOVERY"])
	assert.Equal(t, "", openrouter["ANTHROPIC_API_KEY"])
	assert.Equal(t, "https://openrouter.ai/api/v1", Env(Endpoint{Harness: "pi", Provider: ProviderOpenRouter})["OPENAI_BASE_URL"])
	assert.Equal(t, "local", Env(Endpoint{Harness: "claude", Provider: ProviderOpenAI})["ANTHROPIC_AUTH_TOKEN"])
	assert.Equal(t, "k", Env(Endpoint{Harness: "pi", Provider: ProviderOpenAPI, BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder", Key: "k"})["OPENAI_API_KEY"])
	assert.Equal(t, "qwen3-coder", Env(Endpoint{Harness: "pi", Provider: ProviderOpenAPI, BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder"})["OPENAI_MODEL"])
	proxy := ProxyEnv(Endpoint{Harness: "claude", Provider: ProviderOpenRouter, Model: "deepseek/deepseek-v4.1-flash-1214"}, "https://task.example/api", "tui_run")
	assert.Equal(t, "https://task.example/api/agent/anthropic", proxy["ANTHROPIC_BASE_URL"])
	assert.Equal(t, "deepseek/deepseek-v4.1-flash-1214", proxy["ANTHROPIC_DEFAULT_HAIKU_MODEL"])
	assert.Equal(t, "1", proxy["CLAUDE_CODE_ENABLE_GATEWAY_MODEL_DISCOVERY"])
	assert.Equal(t, "", proxy["ANTHROPIC_API_KEY"])
}

// TestValid reports known harnesses and providers and refuses others.
func TestValid(t *testing.T) {
	t.Parallel()
	assert.Equal(t, true, ValidHarness("claude"))
	assert.Equal(t, false, ValidHarness("nope"))
	assert.Equal(t, true, ValidProvider(""))
	assert.Equal(t, true, ValidResourceProvider(ProviderOpenAPI))
	assert.Equal(t, false, ValidResourceProvider(""))
}
