package agentcfg

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestEnv maps an endpoint to harness, model and provider variables for Claude and OpenAI-compatible harnesses.
func TestEnv(t *testing.T) {
	t.Parallel()
	assert.Len(t, Env(Endpoint{Harness: "claude"}), 1)
	assert.Equal(t, "https://openrouter.ai/api/v1", Env(Endpoint{Harness: "claude", Provider: ProviderOpenRouter})["ANTHROPIC_BASE_URL"])
	assert.Equal(t, "https://openrouter.ai/api/v1", Env(Endpoint{Harness: "pi", Provider: ProviderOpenRouter})["OPENAI_BASE_URL"])
	assert.Equal(t, "local", Env(Endpoint{Harness: "claude", Provider: ProviderOpenAI})["ANTHROPIC_AUTH_TOKEN"])
	assert.Equal(t, "k", Env(Endpoint{Harness: "pi", Provider: ProviderOpenAPI, BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder", Key: "k"})["OPENAI_API_KEY"])
	assert.Equal(t, "qwen3-coder", Env(Endpoint{Harness: "pi", Provider: ProviderOpenAPI, BaseURL: "http://gpu:8080/v1", Model: "qwen3-coder"})["OPENAI_MODEL"])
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
