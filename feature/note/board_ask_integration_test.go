//go:build integration

package note_test

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/note"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
)

// Two questions in one place start two Claude runs side by side: the
// second does not wait for the first to answer.
func TestBoard_AskParallel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, _, ops := askingBoard(t)
	gate := filepath.Join(t.TempDir(), "gate")
	assert.NoError(t, syscall.Mkfifo(gate, 0o600))
	board.AgentCommand = []string{"sh", "-c", "read x < " + gate}

	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()
	first, err := board.Ask(ctx, ops, "", "infra", "first", note.Spoken{})
	assert.NoError(t, err)
	second, err := board.Ask(ctx, ops, "", "infra", "second", note.Spoken{})
	assert.NoError(t, err)

	deadline := time.Now().Add(5 * time.Second)
	for {
		running := 0
		for _, session := range board.Runner.List() {
			if session != nil && session.Status().State == model.StateRunning {
				running++
			}
		}
		if running == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d runs went at once; the second waits for the first", running)
		}
		time.Sleep(10 * time.Millisecond)
	}

	release, err := os.OpenFile(gate, os.O_WRONLY, 0)
	assert.NoError(t, err)
	_, err = release.WriteString("go\n")
	assert.NoError(t, err)
	assert.NoError(t, release.Close())
	settled := map[string]bool{first.ID: false, second.ID: false}
	for left := 2; left > 0; {
		select {
		case e := <-events:
			row, ok := e.Data.(model.Note)
			if ok && row.State != model.NoteOpen && row.State != model.NoteWorking && !settled[row.ID] {
				settled[row.ID] = true
				left--
			}
		case <-time.After(10 * time.Second):
			t.Fatal("the prompts did not settle")
		}
	}
}

// A run with the thread tools gets the thread's ID and the question alone.
func TestBoard_AskEnvThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, _, ops := askingBoard(t)
	board.RunTokens, board.MCPURL = access.NewRunTokens(), func() string { return "http://task-ui.test/api/mcp" }
	board.AgentCommand = []string{"sh", "-c", `env > "$TASK_UI_PROMPT_REPLY"`}

	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()
	thread, err := board.Ask(ctx, ops, "", "infra", "why", note.Spoken{})
	assert.NoError(t, err)
	settles(t, events, thread.ID)

	replies, err := board.Notes.Replies(ctx, []string{thread.ID})
	assert.NoError(t, err)
	var said string
	for _, reply := range replies[thread.ID] {
		if reply.Body != "" {
			said = reply.Body
		}
	}
	assert.Contains(t, said, "TASK_UI_PROMPT=ops:")
	assert.Contains(t, said, "TASK_UI_PROMPT_THREAD="+thread.ID)
	assert.Contains(t, said, "TASK_UI_PROMPT_AGENT=claude")
	assert.Contains(t, said, "TASK_UI_PROMPT_SOURCE=")
}

