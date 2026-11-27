package agent

import (
	"strings"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A live session relays each event as it comes and records the turn's text and result.
func TestStreamLive(t *testing.T) {
	t.Parallel()
	stream := strings.Join([]string{
		`{"type":"system","subtype":"init","session_id":"s1"}`,
		`{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"Working."}]}}`,
		`{"type":"result","result":"Done.","session_id":"s1"}`,
	}, "\n")
	var out strings.Builder
	streamLiveTo(strings.NewReader(stream), &out, nil)
	assert.Contains(t, out.String(), `"type":"result"`)
	assert.Contains(t, out.String(), "Working.")

	var quiet strings.Builder
	streamLiveTo(strings.NewReader("not json\n"), &quiet, nil)
	assert.Equal(t, "not json\n", quiet.String())
}

// A live session names its thread, and the context every run gets follows.
func TestAgent_liveSystem(t *testing.T) {
	t.Parallel()
	a := &Agent{Env: []string{"TASK_UI_LIVE_THREAD=th1", "TASK_UI_TOOLING=git: version control"}}
	system := a.liveSystem()
	assert.Contains(t, system, "thread th1")
	assert.Contains(t, system, "git: version control")
	assert.NotContains(t, (&Agent{}).liveSystem(), "keeps this Claude Code session open")
}
