//go:build integration

package agent

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A live session answers each stdin line, relays the result and keeps its session directory.
func TestAgent_Live(t *testing.T) {
	t.Parallel()
	path := fakeClaude(t, `while IFS= read -r line; do
echo "$line"
echo '{"type":"result","result":"ok","session_id":"01arz3ndektsv4rrffq69g5fav"}'
done`)
	config := filepath.Join(t.TempDir(), "ana_01arz3ndektsv4rrffq69g5fav")
	a := claudeAgent(path, config)
	a.Env = append(a.Env, "TASK_UI_LIVE_DIR="+t.TempDir(), "TASK_UI_LIVE_THREAD=th1")
	var out strings.Builder
	a.Stdout = &out
	a.Stdin = strings.NewReader(`{"type":"user","message":{"role":"user","content":"hello"}}` + "\n")

	assert.NoError(t, a.Live(context.Background()))
	assert.Contains(t, out.String(), `"type":"result"`)
	assert.Contains(t, out.String(), "hello")
	_, err := os.Stat(config)
	assert.NoError(t, err, "a live session keeps its directory for the next start")

	noDir := &Agent{Env: []string{"PATH=" + path}, Stdout: io.Discard, Stderr: io.Discard}
	assert.Error(t, noDir.Live(context.Background()))
}
