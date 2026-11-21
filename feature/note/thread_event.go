package note

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/markdown"
)

// threadCardCut is how much of a tool's input or result a card shows.
const threadCardCut = 4000

// ThreadEvent is one item of a thread's live work, on its topic. It is also
// the shape the pane draws, so a reloaded transcript and a streamed event
// carry the same fields.
type ThreadEvent struct {
	ID       string          `json:"id,omitempty"`
	Note     string          `json:"note"`
	Run      string          `json:"run"`
	Question string          `json:"question"`
	Seq      int64           `json:"seq"`
	Kind     string          `json:"kind"`
	ToolID   string          `json:"tool_id,omitempty"`
	Tool     string          `json:"tool,omitempty"`
	Input    string          `json:"input,omitempty"`
	Error    bool            `json:"error,omitempty"`
	State    string          `json:"state,omitempty"`
	Body     string          `json:"body,omitempty"`
	HTML     string          `json:"html,omitempty"`
	Created  string          `json:"created_at,omitempty"`
	Data     json.RawMessage `json:"data,omitempty"`
}

// EventOf returns the display shape of a stored event, with the tool input
// and result cut the way the pane cuts a card.
func EventOf(event *model.NoteEvent) ThreadEvent {
	out := ThreadEvent{
		ID: event.ID, Note: event.NoteID, Run: event.RunID, Question: event.QuestionID,
		Seq: event.Seq, Kind: event.Kind, ToolID: event.ToolID, Body: event.Body,
	}
	if event.CreatedAt != nil {
		out.Created = event.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
	// A text carries its rendering whatever its data holds: the pane draws it and never parses it.
	if event.Kind == "text" {
		out.HTML = markdown.Message(quote(liveText(event.Body)), "", nil)
	}
	var data struct {
		Name    string          `json:"name"`
		Input   json.RawMessage `json:"input"`
		IsError bool            `json:"is_error"`
		State   string          `json:"state"`
		Tool    string          `json:"tool"`
	}
	if err := json.Unmarshal([]byte(event.Data), &data); err != nil {
		return out
	}
	switch event.Kind {
	case "tool_use":
		out.Tool = data.Name
		out.Input = cardInput(data.Input)
	case "tool_result":
		out.Error = data.IsError
		out.Body = cutCard(out.Body)
	case "status":
		out.State = data.State
		out.Tool = data.Tool
	case "error":
		out.Error = true
	}
	return out
}

// quote draws a live text as the block quote it shows in, each line cited.
func quote(text string) string {
	return "> " + strings.ReplaceAll(strings.TrimSpace(text), "\n", "\n> ")
}

// liveText is a live text as the pane draws it: the ask fence cut, with the line that a form follows.
func liveText(body string) string {
	at := strings.Index(body, "```ask")
	if at < 0 {
		return body
	}
	said := strings.TrimSpace(body[:at])
	if said == "" {
		return liveAsk
	}
	return said + "\n\n" + liveAsk
}

// liveAsk is the line a live text shows where a form would follow.
const liveAsk = "A form follows when the answer ends."

// cardInput is a tool's input as a card shows it: its JSON text, cut.
func cardInput(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return cutCard(string(raw))
	}
	text, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return cutCard(string(text))
}

// cutCard is text as a card holds it, marked where it was cut.
func cutCard(text string) string {
	if len(text) <= threadCardCut {
		return text
	}
	return text[:threadCardCut] + "\n... (truncated)"
}
