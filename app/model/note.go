package model

import (
	"regexp"
	"strings"
	"time"
)

// Note is a thread or one of its comments as the board's readers see it: the
// opening comment of a thread or a reply under it. The storage reads it from
// thread and comment; the API keeps its field names until the front end moves.
type Note struct {
	// ID
	ID string `db:"id" json:"id"`

	// Channel
	Channel string `db:"channel" json:"channel"`

	// Parent ID
	ParentID string `db:"parent_id" json:"parent_id"`

	// User ID
	UserID string `db:"user_id" json:"user_id"`

	// User Name
	UserName string `db:"user_name" json:"user_name"`

	// Body
	Body string `db:"body" json:"body"`

	// Mentions
	Mentions string `db:"mentions" json:"mentions"`

	// State
	State string `db:"state" json:"state"`

	// Run ID
	RunID string `db:"run_id" json:"run_id"`

	// Created At
	CreatedAt *time.Time `db:"created_at" json:"created_at"`

	// Updated At
	UpdatedAt *time.Time `db:"updated_at" json:"updated_at"`

	// About Run ID
	AboutRunID string `db:"about_run_id" json:"about_run_id"`

	// About Workflow Run ID
	AboutWorkflowRunID string `db:"about_workflow_run_id" json:"about_workflow_run_id"`

	// Agent
	Agent string `db:"agent" json:"agent"`

	// Area
	Area string `db:"area" json:"area"`

	// Edited At
	EditedAt *time.Time `db:"edited_at" json:"edited_at"`

	// Fork Of
	ForkOf string `db:"fork_of" json:"fork_of"`

	// Origin
	Origin string `db:"origin" json:"origin"`

	// Deleted At
	DeletedAt *time.Time `db:"deleted_at" json:"deleted_at"`

	// Audio Path
	AudioPath string `db:"audio_path" json:"audio_path"`

	// Spoken
	Spoken string `db:"spoken" json:"spoken"`

	// Workspace ID
	WorkspaceID string `db:"workspace_id" json:"workspace_id"`

	// Project ID
	ProjectID string `db:"project_id" json:"project_id"`

	// Dir
	Dir string `db:"dir" json:"dir"`
}

// NoteEvent is one item of Claude's work on a thread, as the board reads it
// from comment_event.
type NoteEvent struct {
	ID         string     `db:"id" json:"id"`
	NoteID     string     `db:"note_id" json:"note_id"`
	RunID      string     `db:"run_id" json:"run_id"`
	QuestionID string     `db:"question_id" json:"question_id"`
	Seq        int64      `db:"seq" json:"seq"`
	Kind       string     `db:"kind" json:"kind"`
	ToolID     string     `db:"tool_id" json:"tool_id"`
	Body       string     `db:"body" json:"body"`
	Data       string     `db:"data" json:"data"`
	CreatedAt  *time.Time `db:"created_at" json:"created_at"`
}

// NoteParticipant is one reader of a chat thread, as the board reads it from
// thread_participant.
type NoteParticipant struct {
	NoteID     string     `db:"note_id" json:"note_id"`
	UserID     string     `db:"user_id" json:"user_id"`
	UserName   string     `db:"user_name" json:"user_name"`
	LastReadAt *time.Time `db:"last_read_at" json:"last_read_at"`
	CreatedAt  *time.Time `db:"created_at" json:"created_at"`
}

// ChannelNotes is the channel of the notes board, where a note can instruct the agent.
const ChannelNotes = "notes"

// ChannelChat is the channel of a private chat between two users.
const ChannelChat = "chat"

// AreaWorkflows marks a prompt from the Workflows page, which builds and changes workflows.
const AreaWorkflows = "workflows"

// The states of a note for the agent.
const (
	NoteOpen    = "open"
	NoteWorking = "working"
	NoteDone    = "done"
	NoteFailed  = "failed"
)

// mention matches an @name, excluding a colon job ID such as @host:dev1.
var mention = regexp.MustCompile(`(?:^|[\s(\[{,;])@([A-Za-z0-9][A-Za-z0-9._-]*)((?::\S)?)`)

// Mentions returns the user names a text names with @, once each in order, a trailing dot or dash dropped.
func Mentions(text string) []string {
	var names []string
	seen := map[string]bool{}
	for _, m := range mention.FindAllStringSubmatch(text, -1) {
		if m[2] != "" {
			continue
		}
		name := strings.TrimRight(m[1], ".-")
		if name != "" && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}

// EncodeMentions keeps mentions in a column, between spaces, so a query
// finds one with LIKE '% name %'.
func EncodeMentions(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return " " + strings.Join(names, " ") + " "
}

// MentionList returns the users a note names.
func (n *Note) MentionList() []string {
	return strings.Fields(n.Mentions)
}

// Mentioned reports whether a note names the user.
func (n *Note) Mentioned(name string) bool {
	return name != "" && strings.Contains(n.Mentions, " "+name+" ")
}

// Finished reports whether the agent ended the work of the note.
func (n *Note) Finished() bool {
	return n.State == NoteDone || n.State == NoteFailed
}

// IsPrompt reports whether a note is a folder page's prompt or a reply in its thread, kept off the board.
func (n *Note) IsPrompt() bool {
	return n.WorkspaceID != ""
}
