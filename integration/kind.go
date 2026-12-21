package integration

import (
	"strings"
	"unicode"
)

// Kind is an integration task-ui knows: its purpose, the settings it
// takes, and the steps to the credential among them.
type Kind struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Fields      []Field `json:"fields"`
	// Steps are how to get the integration's credential, in order, each
	// a sentence or two with `code` for commands and values.
	Steps []string `json:"steps"`
}

// The integrations.
const (
	Claude     = "claude"
	OpenRouter = "openrouter"
	Local      = "local"
	Forgejo    = "forgejo"
	Beszel     = "beszel"
	STT        = "stt"
)

// WebhookPath is the path of the Forgejo webhook under the instance's
// public URL.
const WebhookPath = "/api/webhooks/forgejo"

// openRouterModel names the model OpenRouter serves every Claude tier by default.
const openRouterModel = "deepseek/deepseek-flash-latest"

// Kinds returns the integrations, in the order Settings lists them.
func Kinds() []Kind {
	return []Kind{
		{
			ID:          Claude,
			Title:       "Claude Code",
			Description: "The Claude Code token used for runs, limited to the users and roles selected below.",
			Fields: []Field{
				{Name: "token", Label: "OAuth token", Secret: true, Env: "CLAUDE_CODE_OAUTH_TOKEN", Placeholder: "sk-ant-oat01-…", Help: "Valid for a year from setup-token; replace it before it ends."},
				{Name: "who", Label: "Who", Optional: true, Who: true, Help: "Who gets the token; none checked is everyone."},
			},
			Steps: []string{
				"On a machine where you are signed in to Claude Code, run `claude setup-token`.",
				"Sign in in the browser it opens. It prints a token starting `sk-ant-oat01-`, valid for a year.",
				"Paste it as the OAuth token here.",
				"Under Who, check the roles and users whose runs get the token: the admin role, and the agent's user, `claude` on most instances, which the agent job of the Notes board runs as. Nothing checked means every run gets it.",
				"Save. Runs by a checked user then use this token. Set a new one before the year ends.",
			},
		},
		{
			ID:          OpenRouter,
			Title:       "OpenRouter",
			Description: "The OpenRouter endpoint and model settings used for Claude runs.",
			Fields: []Field{
				{Name: "token", Label: "API key", Secret: true, Placeholder: "sk-or-v1-…", Help: "Your OpenRouter API key, from openrouter.ai/settings/keys."},
				{Name: "openrouter_api_key", Label: "OpenRouter API key", Optional: true, Env: "OPENROUTER_API_KEY", Source: "token", Help: "OpenRouter's own key field."},
				{Name: "auth_token", Label: "Claude token", Optional: true, Env: "ANTHROPIC_AUTH_TOKEN", Source: "token", Help: "Signs Claude Code in with the API key."},
				{Name: "api_key", Label: "Anthropic API key", Optional: true, Env: "ANTHROPIC_API_KEY", Empty: true, Help: "Left empty when the key signs Claude Code in."},
				{Name: "base_url", Label: "Endpoint URL", Optional: true, Env: "ANTHROPIC_BASE_URL", Default: "https://openrouter.ai/api/v1", Help: "The OpenRouter API endpoint, including /api/v1."},
				{Name: "model", Label: "Model", Optional: true, Env: "ANTHROPIC_MODEL", Default: openRouterModel, Help: "The model every run uses."},
				{Name: "default_fable_model", Label: "Fable model", Optional: true, Env: "ANTHROPIC_DEFAULT_FABLE_MODEL", Default: openRouterModel, Help: "The model the Fable tier uses."},
				{Name: "default_opus_model", Label: "Opus model", Optional: true, Env: "ANTHROPIC_DEFAULT_OPUS_MODEL", Default: openRouterModel, Help: "The model the Opus tier uses."},
				{Name: "default_sonnet_model", Label: "Sonnet model", Optional: true, Env: "ANTHROPIC_DEFAULT_SONNET_MODEL", Default: openRouterModel, Help: "The model the Sonnet tier uses."},
				{Name: "default_haiku_model", Label: "Haiku model", Optional: true, Env: "ANTHROPIC_DEFAULT_HAIKU_MODEL", Default: openRouterModel, Help: "The model the Haiku tier uses."},
				{Name: "subagent_model", Label: "Subagent model", Optional: true, Env: "CLAUDE_CODE_SUBAGENT_MODEL", Default: openRouterModel, Help: "The model subagents use."},
				{Name: "max_context_tokens", Label: "Context window", Optional: true, Env: "CLAUDE_CODE_MAX_CONTEXT_TOKENS", Default: "1000000", Help: "How much context a run plans for."},
				{Name: "auto_compact_window", Label: "Compact window", Optional: true, Env: "CLAUDE_CODE_AUTO_COMPACT_WINDOW", Default: "400000", Help: "How much context fills before it compacts."},
				{Name: "gateway_model_discovery", Label: "Model discovery", Optional: true, Env: "CLAUDE_CODE_ENABLE_GATEWAY_MODEL_DISCOVERY", Default: "1", Help: "Lets Claude Code list the models the gateway serves."},
				{Name: "unknown_model_window", Label: "Unknown model window", Optional: true, Env: "CLAUDE_CODE_DISABLE_UNKNOWN_MODEL_WINDOW_ENFORCEMENT", Default: "1", Help: "Silences warnings about a model with an unknown context window."},
				{Name: "disable_nonessential_traffic", Label: "Nonessential traffic", Optional: true, Env: "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC", Default: "1", Help: "Stops background traffic that is not part of the conversation."},
				{Name: "enable_todo_tools", Label: "Todo tools", Optional: true, Env: "CLAUDE_CODE_ENABLE_TODO_TOOLS", Default: "1", Help: "Lets Claude Code use its todo list tools."},
			},
			Steps: []string{
				"Sign in at `https://openrouter.ai` and open Keys.",
				"Create a key named for this instance, and copy it: OpenRouter shows it once.",
				"The account needs credit, and the model must be one OpenRouter serves; the default is `deepseek/deepseek-flash-latest`.",
				"Paste the key as the API key here, leave the settings on and Save.",
				"A Claude run then asks OpenRouter. Turn a setting off to leave it out of runs; its value stays for the next time it is turned on.",
			},
		},
		{
			ID:          Local,
			Title:       "Local model",
			Description: "An Anthropic-compatible model endpoint on this machine or the LAN.",
			Fields: []Field{
				{Name: "base_url", Label: "Endpoint URL", Env: "ANTHROPIC_BASE_URL", Placeholder: "http://127.0.0.1:8080/v1", Help: "The Anthropic-compatible API endpoint, including /v1."},
				{Name: "token", Label: "API key", Secret: true, Optional: true, Env: "ANTHROPIC_AUTH_TOKEN", Default: "local", Help: "The endpoint's key; a server that takes none accepts the default."},
				{Name: "api_key", Label: "Anthropic API key", Optional: true, Env: "ANTHROPIC_API_KEY", Empty: true, Help: "Left empty when the key signs Claude Code in."},
				{Name: "model", Label: "Model", Optional: true, Env: "ANTHROPIC_MODEL", Help: "The model name the endpoint serves."},
				{Name: "who", Label: "Who", Optional: true, Who: true, Help: "Who gets the endpoint; none checked is everyone."},
			},
			Steps: []string{
				"Serve an OpenAI-compatible model on this machine or the LAN, such as llama.cpp's server or vLLM.",
				"Enter the address its Anthropic-compatible API answers at, with the path, such as `http://127.0.0.1:8080/v1`.",
				"Enter the model's name as the server lists it. A server that takes no key accepts the default one.",
				"Save. Runs then use this endpoint instead of OpenRouter or Claude Code.",
			},
		},
		{
			ID:          Forgejo,
			Title:       "Forgejo",
			Description: "The git host to mirror into workspaces and projects.",
			Fields: []Field{
				{Name: "url", Label: "URL", Placeholder: "https://git.cdn.si", Help: "The Forgejo instance URL."},
				{Name: "token", Label: "Token", Secret: true, Help: "A personal access token for a user who manages the repositories to sync, with read:user, read:organization, read:repository and write:repository scopes; see the Integrations chapter."},
				{Name: "clone", Label: "Clone over", Optional: true, Options: []string{"ssh", "https"}, Help: "SSH clones with the instance keys; HTTPS needs public repositories, as task-ui puts no token in a URL."},
				{Name: "secret", Label: "Webhook secret", Secret: true, Optional: true, Generated: true, Help: "Signs the webhook; leave empty to generate and keep one."},
			},
			Steps: []string{
				"Sign in to Forgejo as a user who is a member of the organisations to sync.",
				"Under Settings, Applications, Generate token, make a token with the scopes `read:user`, `read:organization`, `read:repository` and `write:repository`; the first lists the users, the last is for the push hooks alone.",
				"Enter the instance URL and the token. Keep Clone over at `ssh`, which clones with the instance's git key.",
				"Leave the webhook secret empty: the first save makes one and keeps it.",
				"Save, then Dry run to read what a sync would do, then Sync now: a workspace per organisation, then one per user with a repository the token reads, `<login>/<login>` its home and every other repository a project.",
			},
		},
		{
			ID:          Beszel,
			Title:       "Beszel",
			Description: "The host monitor whose systems fill the Inventory.",
			Fields: []Field{
				{Name: "url", Label: "URL", Placeholder: "http://beszel:8090", Help: "The Beszel hub URL."},
				{Name: "token", Label: "Token", Secret: true, Help: "An impersonation token for a read-only Beszel user; nothing renews it, and changing that user's password revokes it."},
			},
			Steps: []string{
				"In Beszel, add a read-only user that nobody signs in as, with a password nobody keeps.",
				"As a superuser, sign in to the hub's API: `POST /api/collections/_superusers/auth-with-password` with your identity and password answers with your token.",
				"Mint a token for the read-only user with it: `POST /api/collections/users/impersonate/<user id>` with a `duration` in seconds, a decade of them; the guide has both commands as curl. A token of that endpoint is not refreshable, so its duration is the whole of its life.",
				"Enter the hub's URL as task-ui reaches it, and the token.",
				"Save. The Inventory page draws the hub's measures on its hosts. A token the hub refuses says so on the page.",
			},
		},
		{
			ID:          STT,
			Title:       "Speech to text",
			Description: "Speech recognition for the dictation button, using whisper.cpp on this machine.",
			Fields: []Field{
				{Name: "bin", Label: "whisper-cli", Placeholder: "/data/workspaces/<ws>/home/.cache/stt/whisper.cpp/build/bin/whisper-cli", Help: "The whisper.cpp binary built by the stt folder's setup job; its libraries sit beside it."},
				{Name: "model", Label: "Model", Placeholder: "/data/.../whisper.cpp/models/ggml-small.en.bin", Help: "The whisper.cpp speech model the setup job downloads."},
				{Name: "threads", Label: "Threads", Optional: true, Help: "How many CPU cores a transcription may use, 4 by default and 32 at most."},
			},
			Steps: []string{
				"Put the `stt` folder under a workspace's src, from `github.com/titpetric/stt`, and run its `setup` job once: it installs a static ffmpeg, builds whisper.cpp and downloads the model under the workspace's `home/.cache/stt`.",
				"The job prints where it put them. Enter the `whisper-cli` path and the model path here, as the server sees them.",
				"Save. Dictation then transcribes on the server as well as on the device, so a browser that cannot transcribe still dictates.",
				"Transcribing takes the `prompt/edit` permission, the same as asking Claude: the words go nowhere else.",
			},
		},
	}
}

// KindOf returns an integration by ID, or nil.
func KindOf(id string) *Kind {
	for _, kind := range Kinds() {
		if kind.ID == id {
			return &kind
		}
	}
	return nil
}

// Credential names the label of the first secret a user brings, "" for a kind without one.
func (k *Kind) Credential() string {
	for _, field := range k.Fields {
		if !field.Secret || field.Generated {
			continue
		}
		label := []rune(field.Label)
		if len(label) > 1 && unicode.IsUpper(label[1]) {
			return field.Label
		}
		return string(unicode.ToLower(label[0])) + string(label[1:])
	}
	return ""
}

// Field returns a setting by name, or nil.
func (k *Kind) Field(name string) *Field {
	for i := range k.Fields {
		if k.Fields[i].Name == name {
			return &k.Fields[i]
		}
	}
	return nil
}

// ToggleField returns the setting a request's "<name>.enabled" names, nil for any other name.
func (k *Kind) ToggleField(name string) *Field {
	base, ok := strings.CutSuffix(name, ".enabled")
	if !ok {
		return nil
	}
	field := k.Field(base)
	if field == nil || !field.Toggle {
		return nil
	}
	return field
}
