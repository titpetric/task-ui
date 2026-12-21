package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
)

// noteTools posts and replies to notes; a prompt belongs to the dispatcher from a thread.
func noteTools() []Tool {
	str := func(text string) Property { return Property{Type: "string", Description: text} }
	return []Tool{
		{
			Name: "post_note",
			Description: "Leave a note on the board as you, or a reply to one. A note that names a user with @ is an instruction to that user, " +
				"who picks it up with list_notes and reports with note_comment.",
			InputSchema: object(map[string]Property{
				"body":   str("The note, in markdown."),
				"parent": str("The ID of the note to reply to, from list_notes; none leaves a note of its own."),
			}, "body"),
			call: postNote,
		},
	}
}

type postArgs struct {
	Body   string `json:"body"`
	Parent string `json:"parent"`
}

func postNote(ctx context.Context, c *client, args json.RawMessage) (string, error) {
	var in postArgs
	if err := decode(args, &in); err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Body) == "" {
		return "", errors.New("a note needs a body")
	}
	var data []byte
	var err error
	if in.Parent != "" {
		data, err = c.call(ctx, http.MethodPost, "/threads/"+url.PathEscape(in.Parent)+"/comments", api.CommentRequest{Body: in.Body})
	} else {
		data, err = c.call(ctx, http.MethodPost, "/threads", api.ThreadRequest{Kind: "note", Body: in.Body})
	}
	if err != nil {
		return "", err
	}
	var note model.Note
	if err := json.Unmarshal(data, &note); err != nil {
		return "", err
	}
	if note.ParentID != "" {
		return fmt.Sprintf("Replied to note %s as %s, reply %s.", note.ParentID, note.UserName, note.ID), nil
	}
	return fmt.Sprintf("Left note %s as %s.", note.ID, note.UserName), nil
}

type notesArgs struct {
	Mention string `json:"mention"`
	State   string `json:"state"`
	Limit   int    `json:"limit"`
}

type noteList struct {
	Threads []api.ThreadView `json:"threads"`
}

func listNotes(ctx context.Context, c *client, args json.RawMessage) (string, error) {
	in := notesArgs{State: model.NoteOpen, Limit: 20}
	if err := decode(args, &in); err != nil {
		return "", err
	}
	// The API takes * as any user and any state; empty mention is the
	// caller here.
	if in.Mention == "" {
		if user := access.UserFrom(ctx); user != nil {
			in.Mention = user.Name
		}
	}
	q := url.Values{}
	q.Set("kind", "note")
	q.Set("mention", in.Mention)
	q.Set("state", in.State)
	q.Set("limit", fmt.Sprint(in.Limit))
	var out noteList
	if err := c.get(ctx, "/threads?"+q.Encode(), &out); err != nil {
		return "", err
	}
	if len(out.Threads) == 0 {
		return "No notes.", nil
	}
	shown := make([]string, 0, len(out.Threads))
	for _, view := range out.Threads {
		shown = append(shown, showNote(view))
	}
	return strings.Join(shown, "\n"), nil
}

// showNote is a thread with its replies, as text.
func showNote(view api.ThreadView) string {
	var b strings.Builder
	state := view.State
	if state == "" {
		state = "message"
	}
	fmt.Fprintf(&b, "note %s by %s, %s, %s\n%s\n", view.ID, view.UserName, state, when(view.CreatedAt), view.Body)
	if view.RunID != "" {
		fmt.Fprintf(&b, "(run %s)\n", view.RunID)
	}
	for _, reply := range view.Replies {
		fmt.Fprintf(&b, "  reply by %s, %s: %s\n", reply.UserName, when(reply.CreatedAt), strings.ReplaceAll(reply.Body, "\n", "\n    "))
	}
	return b.String()
}

// when is a time as the tools print it.
func when(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Local().Format("2006-01-02 15:04:05")
}

type commentArgs struct {
	ID    string `json:"id"`
	Body  string `json:"body"`
	State string `json:"state"`
}

func noteComment(ctx context.Context, c *client, args json.RawMessage) (string, error) {
	var in commentArgs
	if err := decode(args, &in); err != nil {
		return "", err
	}
	if in.ID == "" {
		return "", errors.New("a note ID is needed")
	}
	if strings.TrimSpace(in.Body) == "" && in.State == "" {
		return "", errors.New("a reply, a state, or both are needed")
	}
	if _, err := c.call(ctx, http.MethodPost, "/threads/"+url.PathEscape(in.ID)+"/comments", api.CommentRequest{Body: in.Body, State: in.State}); err != nil {
		return "", err
	}
	text := "Replied to note " + in.ID
	if in.State != "" {
		text += "; it is " + in.State
	}
	return text + ".", nil
}
