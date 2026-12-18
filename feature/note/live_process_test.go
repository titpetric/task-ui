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

// A multi-block assistant event records every text, thinking and tool block, with the tool input.
func TestLiveRecord_MultiBlock(t *testing.T) {
	t.Parallel()
	event := liveEventOf(t, `{"type":"assistant","message":{"id":"m1","content":[{"type":"thinking","thinking":"think"},{"type":"text","text":"working"},{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go test"}}]}}`)
	rows := liveRecords(event)
	assert.Len(t, rows, 3)
	assert.Equal(t, "thinking", rows[0].kind)
	assert.Equal(t, "text", rows[1].kind)
	assert.Equal(t, "working", rows[1].body)
	assert.Equal(t, "tool_use", rows[2].kind)
	assert.Equal(t, "t1", rows[2].toolID)
	assert.Contains(t, rows[2].data, `"name":"Bash"`)
	assert.Contains(t, rows[2].data, `"command":"go test"`)
}

// A live turn's result carries the tokens it read and wrote, and what it cost,
// so its thread reports the same usage a run's transcript does.
func TestLiveRecord_Usage(t *testing.T) {
	t.Parallel()
	_, _, _, data := liveRecord(liveEventOf(t, `{"type":"result","result":"Done.","num_turns":3,"total_cost_usd":0.25,"usage":{"input_tokens":120,"output_tokens":30,"cache_read_input_tokens":4000}}`))
	assert.Contains(t, data, `"input_tokens":120`)
	assert.Contains(t, data, `"output_tokens":30`)
	assert.Contains(t, data, `"cache_read_input_tokens":4000`)
	assert.Contains(t, data, `"num_turns":3`)
	assert.Contains(t, data, `"cost_usd":0.25`)
}

// A turn reports modelUsage's totals for its models, with total_cost_usd
// when Claude gives one.
func TestLiveUsageOf(t *testing.T) {
	t.Parallel()
	input, output, cached, created, cost := liveUsageOf(liveEventOf(t, `{"type":"result","total_cost_usd":0.5,"usage":{"input_tokens":1,"output_tokens":2},"modelUsage":{"a":{"inputTokens":100,"outputTokens":20,"cacheReadInputTokens":3000,"cacheCreationInputTokens":5,"costUSD":0.2},"b":{"inputTokens":10,"outputTokens":4,"cacheReadInputTokens":500,"cacheCreationInputTokens":0,"costUSD":0.2}}}`))
	assert.Equal(t, 110, input)
	assert.Equal(t, 24, output)
	assert.Equal(t, 3500, cached)
	assert.Equal(t, 5, created)
	assert.Equal(t, 0.5, cost)

	input, output, cached, created, cost = liveUsageOf(liveEventOf(t, `{"type":"result","usage":{"input_tokens":7,"output_tokens":3,"cache_read_input_tokens":11,"cache_creation_input_tokens":2},"total_cost_usd":0.4}`))
	assert.Equal(t, 7, input)
	assert.Equal(t, 3, output)
	assert.Equal(t, 11, cached)
	assert.Equal(t, 2, created)
	assert.Equal(t, 0.4, cost)
}

// A turn sends the question with the author's name, the session holding the rest.
func TestLiveSessions_prompt(t *testing.T) {
	t.Parallel()
	live := NewLiveSessions(nil, &Board{})
	question := &model.Note{ID: "q1", ParentID: "th1", UserName: "ann", Body: "first"}
	assert.Equal(t, "ann:\nfirst", live.prompt(question))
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
