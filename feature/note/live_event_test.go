package note

import (
	"encoding/json"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A stream line fills the result, the text and the session it names.
func TestLiveEvent(t *testing.T) {
	t.Parallel()
	line := `{"type":"assistant","message":{"content":[{"type":"text","text":"hello"}]},"session_id":"s1"}`
	var event liveEvent
	assert.NoError(t, json.Unmarshal([]byte(line), &event))
	assert.Equal(t, "assistant", event.Type)
	assert.Equal(t, "s1", event.SessionID)
	assert.Equal(t, "hello", event.Message.Content[0].Text)
}

// A result line fills what the turn cost.
func TestLiveEvent_Result(t *testing.T) {
	t.Parallel()
	line := `{"type":"result","result":"done","duration_ms":1200,"total_cost_usd":0.5,"usage":{"input_tokens":10,"output_tokens":2}}`
	var event liveEvent
	assert.NoError(t, json.Unmarshal([]byte(line), &event))
	assert.Equal(t, "done", event.Result)
	assert.Equal(t, int64(1200), event.DurationMS)
	assert.Equal(t, 10, event.Usage.InputTokens)
}
