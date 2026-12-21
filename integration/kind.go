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
	Forgejo = "forgejo"
	Beszel  = "beszel"
	STT     = "stt"
)

// WebhookPath is the path of the Forgejo webhook under the instance's
// public URL.
const WebhookPath = "/api/webhooks/forgejo"

// Kinds returns the integrations, in the order Settings lists them.
func Kinds() []Kind {
	return []Kind{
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
