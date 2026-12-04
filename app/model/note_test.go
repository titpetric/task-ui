package model_test

import (
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

func TestMentions(t *testing.T) {
	t.Parallel()
	assert.Equal(t, []string{"claude", "ops"}, model.Mentions("@claude please check, and tell @ops. Thanks @claude."))
	assert.Equal(t, []string{"a.b"}, model.Mentions("(@a.b)"))
	assert.Len(t, model.Mentions("mail me at me@example.com"), 0)
	assert.Len(t, model.Mentions("nothing here"), 0)
	// A job ID with a colon names no user: @host:dev1 is no mention of
	// a user host, while "@ops: look" is one of ops.
	assert.Len(t, model.Mentions("ran @host:dev1 and @host:* and @git:status"), 0)
	assert.Equal(t, []string{"ops"}, model.Mentions("@ops: look at @host:dev1"))
	assert.Equal(t, []string{"ops"}, model.Mentions("ask @ops:"))
}

func TestNote_Mentioned(t *testing.T) {
	t.Parallel()
	note := &model.Note{Mentions: model.EncodeMentions([]string{"claude", "ops"})}
	assert.Equal(t, " claude ops ", note.Mentions)
	assert.True(t, note.Mentioned("claude"))
	assert.False(t, note.Mentioned("clau"))
	assert.False(t, note.Mentioned(""))
	assert.Equal(t, []string{"claude", "ops"}, note.MentionList())
	assert.Equal(t, "", model.EncodeMentions(nil))
}

func TestNoteEvent(t *testing.T) {
	t.Parallel()
	event := &model.NoteEvent{ID: "e", NoteID: "n", RunID: "r", QuestionID: "q", Seq: 2, Kind: "text", ToolID: "t", Body: "hello", Data: "{}"}
	assert.Equal(t, "n", event.NoteID)
	assert.Equal(t, int64(2), event.Seq)
}

func TestNoteParticipant(t *testing.T) {
	t.Parallel()
	participant := &model.NoteParticipant{NoteID: "n", UserID: "u", UserName: "ann", LastReadAt: nil}
	assert.Equal(t, "ann", participant.UserName)
}

func TestNote_Finished(t *testing.T) {
	t.Parallel()
	assert.False(t, (&model.Note{State: model.NoteWorking}).Finished())
	assert.True(t, (&model.Note{State: model.NoteDone}).Finished())
	assert.True(t, (&model.Note{State: model.NoteFailed}).Finished())
}

func TestNote_IsPrompt(t *testing.T) {
	t.Parallel()
	assert.False(t, (&model.Note{}).IsPrompt())
	assert.True(t, (&model.Note{WorkspaceID: "01J", Dir: "malta"}).IsPrompt())
}
