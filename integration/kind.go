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
	Forgejo    = "forgejo"
	Beszel     = "beszel"
	Spotify    = "spotify"
	STT        = "stt"
)

// WebhookPath is the path of the Forgejo webhook under the instance's
// public URL.
const WebhookPath = "/api/webhooks/forgejo"

// openRouterModel names the model OpenRouter serves every Claude tier by default.
const openRouterModel = "deepseek/deepseek-v4.1-flash-1017"

// Kinds returns the integrations, in the order Settings lists them.
func Kinds() []Kind {
	return []Kind{
		{
			ID:          Claude,
			Title:       "Claude Code",
			Description: "The token Claude Code signs in with, from `claude setup-token`; a run gets it as CLAUDE_CODE_OAUTH_TOKEN for the users and roles checked below.",
			Fields: []Field{
				{Name: "token", Label: "OAuth token", Secret: true, Env: "CLAUDE_CODE_OAUTH_TOKEN", Placeholder: "sk-ant-oat01-…", Help: "Valid for a year from setup-token; set a new one before it ends."},
				{Name: "who", Label: "Who", Optional: true, Who: true, Help: "The roles and users whose runs get the token; none checked is everyone."},
			},
			Steps: []string{
				"On a machine where you are signed in to Claude Code, run `claude setup-token`.",
				"Sign in in the browser it opens. It prints a token starting `sk-ant-oat01-`, valid for a year.",
				"Paste it as the OAuth token here.",
				"Under Who, check the roles and users whose runs get it: the admin role, and the agent's user, `claude` on most instances, which the agent job of the Notes board runs as. Nothing checked means every run gets it.",
				"Save. A run of a checked user gets the token as `CLAUDE_CODE_OAUTH_TOKEN`. Set a new token before the year ends.",
			},
		},
		{
			ID:          OpenRouter,
			Title:       "OpenRouter",
			Description: "The gateway Claude Code sends its requests to; while set up, a run gets its variables and none of the Claude Code token.",
			Fields: []Field{
				{Name: "token", Label: "API key", Secret: true, Placeholder: "sk-or-v1-…", Help: "A key from openrouter.ai/settings/keys; it reaches a run as OPENROUTER_API_KEY and ANTHROPIC_AUTH_TOKEN."},
				{Name: "openrouter_api_key", Label: "OPENROUTER_API_KEY", Optional: true, Env: "OPENROUTER_API_KEY", Source: "token", Help: "OpenRouter's own name for the key."},
				{Name: "auth_token", Label: "ANTHROPIC_AUTH_TOKEN", Optional: true, Env: "ANTHROPIC_AUTH_TOKEN", Source: "token", Help: "Signs Claude Code in; it stands in for the Claude Code token."},
				{Name: "api_key", Label: "ANTHROPIC_API_KEY", Optional: true, Env: "ANTHROPIC_API_KEY", Empty: true, Help: "Sent empty, so Claude Code signs in with the key alone."},
				{Name: "base_url", Label: "Base URL", Optional: true, Env: "ANTHROPIC_BASE_URL", Default: "https://openrouter.ai/api", Help: "Where Claude Code sends its requests."},
				{Name: "model", Label: "Model", Optional: true, Env: "ANTHROPIC_MODEL", Default: openRouterModel, Help: "The model every Claude run asks for."},
				{Name: "default_fable_model", Label: "Fable model", Optional: true, Env: "ANTHROPIC_DEFAULT_FABLE_MODEL", Default: openRouterModel, Help: "The model the Fable tier asks for."},
				{Name: "default_opus_model", Label: "Opus model", Optional: true, Env: "ANTHROPIC_DEFAULT_OPUS_MODEL", Default: openRouterModel, Help: "The model the Opus tier asks for."},
				{Name: "default_sonnet_model", Label: "Sonnet model", Optional: true, Env: "ANTHROPIC_DEFAULT_SONNET_MODEL", Default: openRouterModel, Help: "The model the Sonnet tier asks for."},
				{Name: "default_haiku_model", Label: "Haiku model", Optional: true, Env: "ANTHROPIC_DEFAULT_HAIKU_MODEL", Default: openRouterModel, Help: "The model the Haiku tier asks for."},
				{Name: "subagent_model", Label: "Subagent model", Optional: true, Env: "CLAUDE_CODE_SUBAGENT_MODEL", Default: openRouterModel, Help: "The model Claude Code's subagents ask for."},
				{Name: "max_context_tokens", Label: "Context tokens", Optional: true, Env: "CLAUDE_CODE_MAX_CONTEXT_TOKENS", Default: "1000000", Help: "The context window Claude Code plans for."},
				{Name: "auto_compact_window", Label: "Compact window", Optional: true, Env: "CLAUDE_CODE_AUTO_COMPACT_WINDOW", Default: "400000", Help: "How much context fills before it compacts."},
				{Name: "gateway_model_discovery", Label: "Gateway model discovery", Optional: true, Env: "CLAUDE_CODE_ENABLE_GATEWAY_MODEL_DISCOVERY", Default: "1", Help: "Lets Claude Code list the gateway's models."},
				{Name: "unknown_model_window", Label: "Unknown model window", Optional: true, Env: "CLAUDE_CODE_DISABLE_UNKNOWN_MODEL_WINDOW_ENFORCEMENT", Default: "1", Help: "Silences Claude Code's unrecognized_model warning and stops it clamping the context window of a model it does not know."},
				{Name: "disable_nonessential_traffic", Label: "Nonessential traffic", Optional: true, Env: "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC", Default: "1", Help: "Stops traffic that is not the conversation."},
				{Name: "enable_todo_tools", Label: "Todo tools", Optional: true, Env: "CLAUDE_CODE_ENABLE_TODO_TOOLS", Default: "1", Help: "Gives Claude Code its todo tools."},
			},
			Steps: []string{
				"Sign in at `https://openrouter.ai` and open Keys.",
				"Create a key named for this instance, and copy it: OpenRouter shows it once.",
				"The account needs credit, and the model must be one OpenRouter serves; the default is `deepseek/deepseek-v4.1-flash-1017`.",
				"Paste the key as the API key here, leave the switches on and Save.",
				"A Claude run then asks OpenRouter. Switch a variable off to leave it out of the runs; its value stays for the next switch on.",
			},
		},
		{
			ID:          Forgejo,
			Title:       "Forgejo",
			Description: "The git host; Sync makes a workspace of every organisation and of every user whose repositories the token reads, and installs a push hook on each repository it administers.",
			Fields: []Field{
				{Name: "url", Label: "URL", Placeholder: "https://git.cdn.si", Help: "The instance task-ui syncs from."},
				{Name: "token", Label: "Token", Secret: true, Help: "A personal access token of a user who is a member of the organisations to sync, with the scopes read:user, read:organization, read:repository and write:repository, the last for the hooks; see the Integrations chapter."},
				{Name: "clone", Label: "Clone over", Optional: true, Options: []string{"ssh", "https"}, Help: "ssh clones with the instance keys; https needs public repositories, as task-ui puts no token in a URL."},
				{Name: "secret", Label: "Webhook secret", Secret: true, Optional: true, Generated: true, Help: "Signs what Forgejo posts; empty makes one on the first save and keeps it."},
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
			Description: "The host monitor; task-ui folds its systems into the Inventory's hosts, which are task-ui's own rows and stay when this integration goes.",
			Fields: []Field{
				{Name: "url", Label: "URL", Placeholder: "http://beszel:8090", Help: "Where task-ui reaches the hub."},
				{Name: "token", Label: "Token", Secret: true, Help: "An impersonation token of a read-only Beszel user, minted by a superuser for ten years; see the Integrations chapter. Nothing renews one, and changing that user's password revokes it."},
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
			ID:          Spotify,
			Title:       "Spotify",
			Description: "Each user links their own Spotify account, then reads and controls playback, playlists and Liked Songs from prompts, runs and MCP as that user; the tokens are the user's own and reach no run.",
			Fields: []Field{
				{Name: "client_id", Label: "Client ID", Placeholder: "32 hex characters", Help: "From the app at developer.spotify.com."},
				{Name: "client_secret", Label: "Client secret", Secret: true, Help: "From the same app; it stays on the server."},
				{Name: "redirect_uri", Label: "Redirect URI", Optional: true, Path: "/api/integrations/spotify/callback", Help: "Register exactly this address in the app. The instance sets it from its own URL (TASK_UI_URL), which has to be https, or http on a loopback host; nothing entered here is kept."},
				{Name: "scopes", Label: "Access", Optional: true, Options: []string{"read", "write"}, Help: "read asks for the playback state, the playing track, private playlists and the library; write adds playback control, playlist changes and liking. Users link again after a change."},
				{Name: "who", Label: "Who", Optional: true, Who: true, WhoEmpty: "everyone with the spotify_link permission may link", Help: "The roles and users who may link an account; none checked is everyone with the spotify_link permission."},
			},
			Steps: []string{
				"At `https://developer.spotify.com/dashboard` create an app. The app is in Development mode: only the Spotify accounts you add under User Management, 25 at most, can link until Spotify approves an extension.",
				"Under Redirect URIs add the address the Redirect URI row above shows, exactly. It is the instance's own URL and `/api/integrations/spotify/callback`, and it takes no editing here: https, or http on `127.0.0.1` for a local instance.",
				"Copy the app's Client ID and Client secret here, leave Access on `read` unless users should control playback and playlists, and Save.",
				"Playback control needs Spotify Premium and an active device; reading needs neither.",
				"Allow the permission `spotify_link` to the roles or users who may connect an account, and `spotify_control` to those who may change playback, playlists and Liked Songs; both are denied until granted.",
				"Each user then opens `/api/integrations/spotify/authorize` on the instance while signed in, agrees on Spotify's page and is sent back here. `DELETE /api/integrations/spotify/link` disconnects, and deletes the stored tokens.",
			},
		},
		{
			ID:          STT,
			Title:       "Speech to text",
			Description: "The dictation button's words: while a reader dictates, the page posts the audio as it arrives and the server transcribes it with whisper.cpp, on this machine. Without it a clip is kept as an artifact and the prompt thread is asked to transcribe it instead.",
			Fields: []Field{
				{Name: "bin", Label: "whisper-cli", Placeholder: "/data/workspaces/<ws>/home/.cache/stt/whisper.cpp/build/bin/whisper-cli", Help: "The binary the stt folder's setup job builds. Its libraries sit beside it and are loaded from there."},
				{Name: "model", Label: "Model", Placeholder: "/data/.../whisper.cpp/models/ggml-small.en.bin", Help: "The ggml model the same job downloads. small.en reads English on a CPU at about real time."},
				{Name: "threads", Label: "Threads", Optional: true, Help: "How many cores one clip takes, 4 by default and 32 at most. A clip arrives every few seconds, so this is what decides whether the words keep up."},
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

// Credential names what the steps lead to, for their heading: the label
// of the first secret the user brings, "token" or "OAuth token"; "" for a
// kind without one.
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

// ToggleField returns the setting a request's "<name>.enabled" names, a
// setting with a switch; nil for any other name.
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
