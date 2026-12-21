// Package agentcfg lists the agent harnesses and endpoint providers and maps a
// resolved endpoint to the environment its run gets.
package agentcfg

import (
	"slices"
	"strings"
)

// The providers a profile or a model resource names. The empty provider on a
// profile falls back to the default model resource.
const (
	ProviderAnthropic  = "anthropic"
	ProviderOpenRouter = "openrouter"
	ProviderOpenAI     = "openai"
	ProviderOpenAPI    = "openapi"
)

// Harnesses are the agent CLIs a profile or a combo takes.
var Harnesses = []string{"claude", "pi", "opencode", "herdr"}

// Providers are the endpoints a profile takes; the empty string takes the default model resource.
var Providers = []string{"", ProviderAnthropic, ProviderOpenRouter, ProviderOpenAI}

// ResourceProviders are the providers a model resource takes.
var ResourceProviders = []string{ProviderAnthropic, ProviderOpenRouter, ProviderOpenAI, ProviderOpenAPI}

// EnvHarnessPin and EnvModelID pin a run to a harness and model resource.
const (
	EnvHarnessPin = "TASK_UI_AGENT_HARNESS_PIN"
	EnvModelID    = "TASK_UI_AGENT_MODEL_ID"
)

// Endpoint is the resolved harness and model endpoint an agent's runs use.
type Endpoint struct {
	Harness    string
	Provider   string
	BaseURL    string
	Model      string
	Key        string
	ResourceID string
}

// ValidHarness reports whether name is a known harness.
func ValidHarness(name string) bool {
	return slices.Contains(Harnesses, name)
}

// ValidProvider reports whether name is a known profile provider, empty
// included.
func ValidProvider(name string) bool {
	return slices.Contains(Providers, name)
}

// ValidResourceProvider reports whether name is a known resource provider.
func ValidResourceProvider(name string) bool {
	return slices.Contains(ResourceProviders, name)
}

// claudeModel sets the selected model and the aliases Claude Code resolves its subagents and defaults through.
func claudeModel(vars map[string]string, model string) {
	if model == "" {
		return
	}
	vars["ANTHROPIC_MODEL"] = model
	vars["ANTHROPIC_DEFAULT_FABLE_MODEL"] = model
	vars["ANTHROPIC_DEFAULT_OPUS_MODEL"] = model
	vars["ANTHROPIC_DEFAULT_SONNET_MODEL"] = model
	vars["ANTHROPIC_DEFAULT_HAIKU_MODEL"] = model
	vars["CLAUDE_CODE_SUBAGENT_MODEL"] = model
	vars["CLAUDE_CODE_ENABLE_GATEWAY_MODEL_DISCOVERY"] = "1"
}

// claudeAuth clears conflicting Claude credentials so only the selected endpoint authenticates.
func claudeAuth(vars map[string]string) {
	vars["CLAUDE_CODE_OAUTH_TOKEN"] = ""
	vars["ANTHROPIC_API_KEY"] = ""
}

// ProxyEnv maps an endpoint to the task-ui model proxy, authenticating with the run token instead of the remote key.
func ProxyEnv(e Endpoint, apiURL, token string) map[string]string {
	base := strings.TrimRight(strings.TrimSpace(apiURL), "/")
	if strings.HasSuffix(base, "/api") {
		base = strings.TrimSuffix(base, "/api")
	}
	vars := map[string]string{}
	if e.Harness != "" {
		vars["TASK_UI_HARNESS"] = e.Harness
	}
	if e.Model != "" {
		vars["TASK_UI_MODEL"] = e.Model
	}
	claude := e.Harness == "" || e.Harness == "claude"
	if claude {
		claudeAuth(vars)
		vars["ANTHROPIC_BASE_URL"] = base + "/api/agent/anthropic"
		vars["ANTHROPIC_AUTH_TOKEN"] = token
		claudeModel(vars, e.Model)
		return vars
	}
	vars["OPENAI_BASE_URL"] = base + "/api/agent/openai/v1"
	vars["OPENAI_API_KEY"] = token
	if e.Model != "" {
		vars["OPENAI_MODEL"] = e.Model
	}
	return vars
}

// Env returns the environment variables an endpoint adds to a run: Claude
// reads ANTHROPIC_*, OpenAI-compatible harnesses read OPENAI_*, and both see
// the model and harness names.
func Env(e Endpoint) map[string]string {
	vars := map[string]string{}
	if e.Harness != "" {
		vars["TASK_UI_HARNESS"] = e.Harness
	}
	if e.Provider == "" {
		return vars
	}
	if e.Model != "" {
		vars["TASK_UI_MODEL"] = e.Model
	}
	claude := e.Harness == "" || e.Harness == "claude"
	switch e.Provider {
	case ProviderOpenAI, ProviderOpenAPI:
		key := e.Key
		if key == "" {
			key = "local"
		}
		if claude {
			claudeAuth(vars)
			if e.BaseURL != "" {
				vars["ANTHROPIC_BASE_URL"] = e.BaseURL
			}
			claudeModel(vars, e.Model)
			vars["ANTHROPIC_AUTH_TOKEN"] = key
		}
		if e.BaseURL != "" {
			vars["OPENAI_BASE_URL"] = e.BaseURL
		}
		if e.Model != "" {
			vars["OPENAI_MODEL"] = e.Model
		}
		vars["OPENAI_API_KEY"] = key
	case ProviderAnthropic:
		claudeAuth(vars)
		if e.BaseURL != "" {
			vars["ANTHROPIC_BASE_URL"] = e.BaseURL
		}
		claudeModel(vars, e.Model)
		if e.Key != "" {
			vars["ANTHROPIC_AUTH_TOKEN"] = e.Key
		}
	case ProviderOpenRouter:
		if claude {
			base := e.BaseURL
			if base == "" {
				base = "https://openrouter.ai/api/v1"
			}
			claudeAuth(vars)
			vars["ANTHROPIC_BASE_URL"] = base
			claudeModel(vars, e.Model)
			if e.Key != "" {
				vars["ANTHROPIC_AUTH_TOKEN"] = e.Key
			}
		}
		switch {
		case e.BaseURL != "":
			vars["OPENAI_BASE_URL"] = e.BaseURL
		case !claude:
			vars["OPENAI_BASE_URL"] = "https://openrouter.ai/api/v1"
		}
		if e.Model != "" {
			vars["OPENAI_MODEL"] = e.Model
		}
		if e.Key != "" {
			vars["OPENAI_API_KEY"] = e.Key
			vars["OPENROUTER_API_KEY"] = e.Key
		}
	}
	return vars
}
