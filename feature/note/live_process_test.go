package note

import (
	"encoding/json"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// A stream-json line becomes the transcript record of its kind, empty when the pane ignores it.
func TestLiveRecord(t *testing.T) {
	t.Parallel()
	kind, body, _, data := liveRecord(liveEventOf(t, `{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"Working."}]}}`))
	assert.Equal(t, "text", kind)
	assert.Equal(t, "Working.", body)
	assert.Contains(t, data, "m1")

	kind, _, toolID, _ := liveRecord(liveEventOf(t, `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash"}]}}`))
	assert.Equal(t, "tool_use", kind)
	assert.Equal(t, "t1", toolID)

	kind, body, _, _ = liveRecord(liveEventOf(t, `{"type":"result","result":"Done."}`))
	assert.Equal(t, "result", kind)
	assert.Equal(t, "Done.", body)

	kind, _, _, _ = liveRecord(liveEventOf(t, `{"type":"system","subtype":"other"}`))
	assert.Equal(t, "", kind)
}

// A turn sends the question with the author's name, the session holding the rest.
func TestLiveSessions_prompt(t *testing.T) {
	t.Parallel()
	live := NewLiveSessions(nil, &Board{})
	answer := &model.Note{ID: "a1", ParentID: "th1", UserName: "ann", Body: "again"}
	assert.Equal(t, "ann:\nagain", live.prompt(answer, &liveProcess{root: &model.Note{ID: "th1"}}))
}

// A turn's run row names the run, the folder and the Claude session.
func TestProcRun(t *testing.T) {
	t.Parallel()
	run := procRun(&model.Note{ID: "a1", RunID: "r1"}, &liveProcess{session: "s1", folder: "infra", dir: "api"})
	assert.Equal(t, "r1", run.ID)
	assert.Equal(t, "infra", run.Folder)
	assert.Equal(t, "api", run.Dir)
	assert.Equal(t, "s1", run.ClaudeSession)
	assert.Equal(t, model.StateRunning, run.State)
}

// liveEventOf parses one stream-json line.
func liveEventOf(t *testing.T, line string) liveEvent {
	t.Helper()
	var event liveEvent
	assert.NoError(t, json.Unmarshal([]byte(line), &event))
	return event
}
