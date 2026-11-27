//go:build integration

package note_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/event"
	"github.com/titpetric/task-ui/feature/note"
	"github.com/titpetric/task-ui/feature/recording"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// liveIntegrations signs a run in to the fake Claude.
type liveIntegrations struct{}

func (liveIntegrations) Env(context.Context, string, string) (map[string]string, error) {
	return map[string]string{"CLAUDE_CODE_OAUTH_TOKEN": "test"}, nil
}

// liveBoard is a board whose prompts run a fake Claude that answers every turn.
func liveBoard(t *testing.T) (*note.Board, *note.LiveSessions, *storage.LiveStorage, *model.User) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	users, runs, liveStore := storage.NewUserStorage(db), storage.NewRunStorage(db), storage.NewLiveStorage(db)
	ops := &model.User{Name: "ops", Role: model.RoleAdmin}
	assert.NoError(t, users.Create(ctx, ops))
	root := t.TempDir()
	assert.NoError(t, os.Mkdir(filepath.Join(root, "infra"), 0o755))
	infra := &folder.Folder{ID: "infra", Title: "infra", Dir: filepath.Join(root, "infra")}
	manager := runner.New(runner.Options{Runs: runs, Recordings: &recording.Store{Root: t.TempDir()}, Integrations: liveIntegrations{}})
	board := &note.Board{
		Notes: storage.NewNoteStorage(db), NoteEvents: storage.NewNoteEventStorage(db), Users: users, Runs: runs,
		Catalogue: folders{infra}, Runner: manager, Events: event.NewBus(),
		Root: root, AgentCommand: []string{"sh", "-c", "exec " + fakeLiveClaude(t)},
	}
	live := note.NewLiveSessions(liveStore, board)
	board.Live = live
	return board, live, liveStore, ops
}

// fakeLiveClaude writes a claude that reads turns and answers each with a result.
func fakeLiveClaude(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "claude")
	body := `#!/bin/sh
while IFS= read -r line; do
printf '%s\n' "$line" >> "$TASK_UI_LIVE_DIR/input.log"
echo '{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"ok"}]}}'
echo '{"type":"result","result":"answered"}'
done
`
	assert.NoError(t, os.WriteFile(path, []byte(body), 0o755))
	return path
}

// Two turns of one thread go through one process, and the second answers at once.
func TestLiveSessions_Dispatch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, live, liveStore, ops := liveBoard(t)
	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()

	thread, err := board.Ask(ctx, ops, "", "infra", "first", note.Spoken{})
	assert.NoError(t, err)
	settles(t, events, thread.ID)

	replies, err := board.Notes.Replies(ctx, []string{thread.ID})
	assert.NoError(t, err)
	assert.Len(t, replies[thread.ID], 1)
	assert.Equal(t, "answered", replies[thread.ID][0].Body)

	sent, err := os.ReadFile(filepath.Join(board.Root, "infra", "input.log"))
	assert.NoError(t, err)
	assert.Contains(t, string(sent), `"content":"ops:\nfirst"`)

	session, err := liveStore.Session(ctx, thread.ID)
	assert.NoError(t, err)
	assert.NotEqual(t, "", session.ClaudeSession)

	_, err = board.Ask(ctx, ops, thread.ID, "", "second", note.Spoken{})
	assert.NoError(t, err)
	settles(t, events, thread.ID)
	replies, err = board.Notes.Replies(ctx, []string{thread.ID})
	assert.NoError(t, err)
	assert.Len(t, replies[thread.ID], 3, "the second question and its answer follow the first")

	sent, err = os.ReadFile(filepath.Join(board.Root, "infra", "input.log"))
	assert.NoError(t, err)
	assert.Contains(t, string(sent), `"content":"ops:\nsecond"`)

	live.Stop(thread.ID)
}

// Stop keeps the Claude session, and the startup cleanup lists it.
func TestLiveSessions_SessionIDs(t *testing.T) {
	t.Parallel()
	_, live, liveStore, _ := liveBoard(t)
	ctx := context.Background()
	assert.NoError(t, liveStore.Put(ctx, &model.LiveSession{ThreadID: "th1", ClaudeSession: "s1", State: "idle"}))
	assert.Equal(t, []string{"s1"}, live.SessionIDs(ctx))

	live.Stop("th1")
	ids := live.SessionIDs(ctx)
	assert.Len(t, ids, 1, "a stop keeps the session to resume")
	_, err := liveStore.Session(ctx, "th1")
	assert.NoError(t, err)
}

// Remove forgets a thread's session and the turns that waited for it.
func TestLiveSessions_Remove(t *testing.T) {
	t.Parallel()
	_, live, liveStore, _ := liveBoard(t)
	ctx := context.Background()
	assert.NoError(t, liveStore.Put(ctx, &model.LiveSession{ThreadID: "th1", ClaudeSession: "s1", State: "idle"}))
	assert.NoError(t, liveStore.Enqueue(ctx, &model.LiveTurn{ThreadID: "th1"}))

	live.Remove(ctx, "th1")
	_, err := liveStore.Session(ctx, "th1")
	assert.ErrorIs(t, err, storage.ErrNotFound)
	turns, err := liveStore.Turns(ctx, "th1")
	assert.NoError(t, err)
	assert.Len(t, turns, 0)
}

// A restart fails the turn it cut short and leaves the session idle.
func TestLiveSessions_Fail(t *testing.T) {
	t.Parallel()
	_, live, liveStore, _ := liveBoard(t)
	ctx := context.Background()
	assert.NoError(t, liveStore.Put(ctx, &model.LiveSession{ThreadID: "th1", ClaudeSession: "s1", State: "active"}))
	assert.NoError(t, liveStore.Enqueue(ctx, &model.LiveTurn{ThreadID: "th1", State: "sent"}))

	live.Fail(ctx, "th1", "restarted")
	session, err := liveStore.Session(ctx, "th1")
	assert.NoError(t, err)
	assert.Equal(t, "idle", session.State)
	turns, err := liveStore.Turns(ctx, "th1")
	assert.NoError(t, err)
	assert.Equal(t, "failed", turns[0].State)
	assert.Equal(t, "restarted", turns[0].Error)
}
