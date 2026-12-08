package note

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// sink is a process's stdin a test reads back.
type sink struct {
	bytes.Buffer
	err error
}

func (s *sink) Close() error { return nil }

func (s *sink) Write(p []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	return s.Buffer.Write(p)
}

// A refused form is sent back to the agent as the correction a turn reads.
func TestRetryAnswer(t *testing.T) {
	t.Parallel()
	var out sink
	proc := &liveProcess{stdin: &out}
	turn := &model.LiveTurn{ID: "t1"}
	(&LiveSessions{}).retryAnswer(proc, turn, errors.New("ask: field \"a\": option 1: it has no value"))

	line, err := out.ReadString('\n')
	assert.NoError(t, err)
	var sent liveInput
	assert.NoError(t, json.Unmarshal([]byte(line), &sent))
	assert.Equal(t, "user", sent.Message.Role)
	assert.True(t, strings.Contains(sent.Message.Content, "Your reply was not posted"))
	assert.True(t, strings.Contains(sent.Message.Content, "it has no value"))
	assert.True(t, sent.UUID != "")
}
