//go:build integration

package note_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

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
	return liveBoardWith(t, fakeLiveClaude(t))
}

// harnessLiveBoard is a board whose agent runs a shell harness script.
func harnessLiveBoard(t *testing.T, script string) (*note.Board, *note.LiveSessions, *storage.LiveStorage, *model.User, *model.User) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	users, runs, liveStore, workspaces := storage.NewUserStorage(db), storage.NewRunStorage(db), storage.NewLiveStorage(db), storage.NewWorkspaceStorage(db)
	agents := storage.NewAgentStorage(db)
	ops := &model.User{Name: "ops", Role: model.RoleAdmin}
	agent := &model.User{Name: "harness-agent", Role: model.RoleViewer, AgentReply: true, Mcp: true}
	assert.NoError(t, users.Create(ctx, ops))
	assert.NoError(t, users.Create(ctx, agent))
	assert.NoError(t, agents.Set(ctx, &model.UserAgentProfile{UserID: agent.ID, Harness: "opencode"}))
	assert.NoError(t, workspaces.Create(ctx, &model.Workspace{Folder: "infra", Title: "infra"}))
	root := t.TempDir()
	home := folder.HomeDir(root, "infra")
	assert.NoError(t, os.MkdirAll(home, 0o755))
	infra := &folder.Folder{ID: "infra", Title: "infra", Dir: home}
	manager := runner.New(runner.Options{Runs: runs, Workspaces: workspaces, Recordings: &recording.Store{Root: t.TempDir()}, Integrations: liveIntegrations{}, ClaudeDir: t.TempDir(), Agents: agents})
	board := &note.Board{
		Notes: storage.NewNoteStorage(db), NoteEvents: storage.NewNoteEventStorage(db), Users: users, Agents: agents, Runs: runs, Workspaces: workspaces,
		Catalogue: folders{infra}, Runner: manager, Events: event.NewBus(), Root: root, AgentCommand: []string{"sh", "-c", script},
	}
	live := note.NewLiveSessions(liveStore, board)
	board.Live = live
	return board, live, liveStore, ops, agent
}

// liveBoardWith is liveBoard with the fake claude a test names.
func liveBoardWith(t *testing.T, claude string) (*note.Board, *note.LiveSessions, *storage.LiveStorage, *model.User) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	users, runs, liveStore, workspaces := storage.NewUserStorage(db), storage.NewRunStorage(db), storage.NewLiveStorage(db), storage.NewWorkspaceStorage(db)
	ops := &model.User{Name: "ops", Role: model.RoleAdmin}
	assert.NoError(t, users.Create(ctx, ops))
	assert.NoError(t, workspaces.Create(ctx, &model.Workspace{Folder: "infra", Title: "infra"}))
	root := t.TempDir()
	home := folder.HomeDir(root, "infra")
	assert.NoError(t, os.MkdirAll(home, 0o755))
	infra := &folder.Folder{ID: "infra", Title: "infra", Dir: home}
	manager := runner.New(runner.Options{Runs: runs, Workspaces: workspaces, Recordings: &recording.Store{Root: t.TempDir()}, Integrations: liveIntegrations{}})
	board := &note.Board{
		Notes: storage.NewNoteStorage(db), NoteEvents: storage.NewNoteEventStorage(db), Users: users, Runs: runs, Workspaces: workspaces,
		Catalogue: folders{infra}, Runner: manager, Events: event.NewBus(),
		Root: root, AgentCommand: []string{"sh", "-c", "exec " + claude},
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

	sent, err := os.ReadFile(filepath.Join(folder.HomeDir(board.Root, "infra"), "input.log"))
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

	sent, err = os.ReadFile(filepath.Join(folder.HomeDir(board.Root, "infra"), "input.log"))
	assert.NoError(t, err)
	assert.Contains(t, string(sent), `"content":"ops:\nsecond"`)

	live.Stop(thread.ID)
}

// Every turn's answer names the run that wrote it, not the run the session
// was started on: a second note of a live thread keeps its own answer and
// its own work, so the pane never reads it as the first turn's.
func TestLiveSessions_SecondTurnNamesItsRun(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, live, _, ops := liveBoard(t)
	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()

	thread, err := board.Ask(ctx, ops, "", "infra", "first", note.Spoken{})
	assert.NoError(t, err)
	settles(t, events, thread.ID)

	_, err = board.Ask(ctx, ops, thread.ID, "", "second", note.Spoken{})
	assert.NoError(t, err)
	settles(t, events, thread.ID)

	replies, err := board.Notes.Replies(ctx, []string{thread.ID})
	assert.NoError(t, err)
	assert.Len(t, replies[thread.ID], 3, "an answer, a question and its answer")

	first, second := replies[thread.ID][0], replies[thread.ID][2]
	assert.True(t, first.RunID != "", "the first answer names its run")
	assert.True(t, second.RunID != "", "the second answer names its run")
	assert.True(t, first.RunID != second.RunID, "each turn keeps the run that wrote it")

	thread, err = board.Notes.Get(ctx, thread.ID)
	assert.NoError(t, err)
	assert.Equal(t, second.RunID, thread.RunID, "the thread holds the latest run")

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

// Retry runs a question again and answers in a new reply.
func TestBoard_Retry(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, live, _, ops := liveBoard(t)
	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()

	root := &model.Note{Channel: model.ChannelNotes, UserName: ops.Name, UserID: ops.ID, Body: "first", State: model.NoteDone, WorkspaceID: "infra", Dir: "infra"}
	assert.NoError(t, board.Notes.Create(ctx, root))
	question := &model.Note{ParentID: root.ID, UserName: ops.Name, UserID: ops.ID, Body: "again", State: model.NoteOpen}
	assert.NoError(t, board.Notes.Create(ctx, question))

	again, err := board.Retry(ctx, ops, root, question)
	assert.NoError(t, err)
	settles(t, events, root.ID)
	saved, err := board.Notes.Get(ctx, again.ID)
	assert.NoError(t, err)
	assert.Equal(t, "answered", saved.Body)

	sent, err := os.ReadFile(filepath.Join(folder.HomeDir(board.Root, "infra"), "input.log"))
	assert.NoError(t, err)
	assert.Contains(t, string(sent), `"content":"ops:\nagain"`)
	live.Stop(root.ID)
}

// A restart asks the turn it cut short again, on the same live session.
func TestLiveSessions_RecoverRetries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, live, liveStore, ops := liveBoard(t)
	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()

	root := &model.Note{Channel: model.ChannelNotes, UserName: ops.Name, UserID: ops.ID, Body: "first", State: model.NoteWorking, WorkspaceID: "infra", Dir: "infra", RunID: "r-old"}
	assert.NoError(t, board.Notes.Create(ctx, root))
	question := &model.Note{ParentID: root.ID, UserName: ops.Name, UserID: ops.ID, Body: "keep going", State: model.NoteOpen}
	assert.NoError(t, board.Notes.Create(ctx, question))
	answer := &model.Note{ParentID: root.ID, UserName: "claude", Agent: "claude", RunID: "r-old", State: model.NoteWorking}
	assert.NoError(t, board.Notes.CreateAnswer(ctx, answer))
	assert.NoError(t, liveStore.Put(ctx, &model.LiveSession{ThreadID: root.ID, UserID: ops.ID, UserName: ops.Name, ClaudeSession: "s1", Dir: "infra", WorkspaceID: "infra", State: "active"}))
	assert.NoError(t, liveStore.Enqueue(ctx, &model.LiveTurn{ThreadID: root.ID, QuestionID: question.ID, AnswerID: answer.ID, UserID: ops.ID, UserName: ops.Name}))
	turns, err := liveStore.Turns(ctx, root.ID)
	assert.NoError(t, err)
	assert.NoError(t, liveStore.Turn(ctx, turns[0].ID))

	assert.NoError(t, board.Recover(ctx))
	settles(t, events, root.ID)

	sent, err := os.ReadFile(filepath.Join(folder.HomeDir(board.Root, "infra"), "input.log"))
	assert.NoError(t, err)
	assert.Contains(t, string(sent), `"content":"ops:\nkeep going"`)

	replies, err := board.Notes.Replies(ctx, []string{root.ID})
	assert.NoError(t, err)
	assert.Equal(t, "answered", replies[root.ID][1].Body, "the answer follows the question")
	live.Stop(root.ID)
}

// Interrupted returns the last turn a restart cut short.
func TestLiveSessions_Interrupted(t *testing.T) {
	t.Parallel()
	_, live, liveStore, _ := liveBoard(t)
	ctx := context.Background()
	assert.NoError(t, liveStore.Put(ctx, &model.LiveSession{ThreadID: "th1", ClaudeSession: "s1", State: "active"}))
	assert.NoError(t, liveStore.Enqueue(ctx, &model.LiveTurn{ThreadID: "th1", QuestionID: "q1", AnswerID: "a1"}))
	assert.NoError(t, liveStore.Enqueue(ctx, &model.LiveTurn{ThreadID: "th1", QuestionID: "q2", AnswerID: "a2", State: "sent"}))

	turn, ok := live.Interrupted(ctx, "th1")
	assert.True(t, ok)
	assert.Equal(t, "q2", turn.QuestionID)
	assert.Equal(t, "a2", turn.AnswerID)

	_, ok = live.Interrupted(ctx, "th2")
	assert.False(t, ok)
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

// Stop signals the group, so a process that ignores EOF and TERM still dies.
func TestLiveSessions_StopKillsStubborn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, live, _, ops := liveBoardWith(t, stubbornClaude(t))
	live.Grace = 100 * time.Millisecond

	thread, err := board.Ask(ctx, ops, "", "infra", "first", note.Spoken{})
	assert.NoError(t, err)
	pid := waitPID(t, filepath.Join(folder.HomeDir(board.Root, "infra"), "pid"))
	pgid, err := syscall.Getpgid(pid)
	assert.NoError(t, err)
	assert.Equal(t, pid, pgid, "the live process leads its own group")
	t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL) })

	done := make(chan struct{})
	go func() {
		live.Stop(thread.ID)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop did not return")
	}
	waitExit(t, pid)
}

// A non-Claude harness runs a thread's messages one at a time and resumes its named session.
func TestLiveSessions_HarnessQueue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	logPath := filepath.Join(t.TempDir(), "turns.log")
	script := `printf 'session=%s resume=%s harness=%s\n' "$TASK_UI_CLAUDE_SESSION" "$TASK_UI_CLAUDE_RESUME" "$TASK_UI_AGENT_HARNESS" >> "` + logPath + `"
if [ -n "$TASK_UI_HARNESS_SESSION_FILE" ] && [ ! -s "$TASK_UI_HARNESS_SESSION_FILE" ]; then printf 'ses_captured' > "$TASK_UI_HARNESS_SESSION_FILE"; fi
sleep 0.25
printf 'answered\n' > "$TASK_UI_PROMPT_REPLY"`
	board, live, liveStore, ops, agent := harnessLiveBoard(t, script)
	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()

	thread, err := board.AskAs(ctx, ops, "", "infra", "first", note.Spoken{}, agent.Name, "")
	assert.NoError(t, err)
	_, err = board.Ask(ctx, ops, thread.ID, "", "second", note.Spoken{})
	assert.NoError(t, err)
	settles(t, events, thread.ID)

	replies, err := board.Notes.Replies(ctx, []string{thread.ID})
	assert.NoError(t, err)
	assert.Len(t, replies[thread.ID], 3, "both questions are answered in order")
	assert.Equal(t, "answered", replies[thread.ID][0].Body)
	assert.Equal(t, "answered", replies[thread.ID][2].Body)

	data, err := os.ReadFile(logPath)
	assert.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	assert.Len(t, lines, 2, "one harness process ran each queued turn")
	assert.Contains(t, lines[0], "resume= harness=opencode")
	assert.Contains(t, lines[1], "session=ses_captured resume=1 harness=opencode")

	session, err := liveStore.Session(ctx, thread.ID)
	assert.NoError(t, err)
	assert.Equal(t, "ses_captured", session.ClaudeSession)
	live.Stop(thread.ID)
}

// slowLiveClaude writes a claude that answers each turn after a pause.
func slowLiveClaude(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "claude")
	body := `#!/bin/sh
while IFS= read -r line; do
printf '%s\n' "$line" >> "$TASK_UI_LIVE_DIR/input.log"
sleep 0.3
echo '{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"ok"}]}}'
echo '{"type":"result","result":"drained"}'
done
`
	assert.NoError(t, os.WriteFile(path, []byte(body), 0o755))
	return path
}

// waitSent waits for a thread's turn to reach the process.
func waitSent(t *testing.T, liveStore *storage.LiveStorage, threadID string) {
	t.Helper()
	for i := 0; i < 400; i++ {
		turns, err := liveStore.Turns(context.Background(), threadID)
		if err == nil {
			for _, turn := range turns {
				if turn.State == "sent" {
					return
				}
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the turn was not sent")
}

// A shutdown waits for the turn in flight to answer instead of cutting it.
func TestLiveSessions_ShutdownDrainsTurn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, live, liveStore, ops := liveBoardWith(t, slowLiveClaude(t))
	thread, err := board.Ask(ctx, ops, "", "infra", "first", note.Spoken{})
	assert.NoError(t, err)
	waitSent(t, liveStore, thread.ID)

	done := make(chan struct{})
	go func() {
		drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		live.Shutdown(drain)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Shutdown did not return")
	}

	replies, err := board.Notes.Replies(ctx, []string{thread.ID})
	assert.NoError(t, err)
	assert.Equal(t, "drained", replies[thread.ID][0].Body, "the turn answered before the process stopped")

	got, err := board.Notes.Get(ctx, thread.ID)
	assert.NoError(t, err)
	assert.Equal(t, model.NoteDone, got.State)
}

// Shutdown stops every live process, without a Stop per thread first.
func TestLiveSessions_Shutdown(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, live, _, ops := liveBoardWith(t, stubbornClaude(t))
	live.Grace = 100 * time.Millisecond

	_, err := board.Ask(ctx, ops, "", "infra", "first", note.Spoken{})
	assert.NoError(t, err)
	pid := waitPID(t, filepath.Join(folder.HomeDir(board.Root, "infra"), "pid"))
	pgid, err := syscall.Getpgid(pid)
	assert.NoError(t, err)
	assert.Equal(t, pid, pgid, "the live process leads its own group")
	t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL) })

	done := make(chan struct{})
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
		defer cancel()
		live.Shutdown(ctx)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Shutdown did not return")
	}
	waitExit(t, pid)
}

// A process over its memory limit is stopped and the turn fails with that.
func TestLiveSessions_MemoryKill(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, live, _, ops := liveBoardWith(t, stubbornClaude(t))
	live.Grace = 100 * time.Millisecond
	board.AgentMemoryLimit = 1
	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()

	thread, err := board.Ask(ctx, ops, "", "infra", "first", note.Spoken{})
	assert.NoError(t, err)
	settles(t, events, thread.ID)

	replies, err := board.Notes.Replies(ctx, []string{thread.ID})
	assert.NoError(t, err)
	assert.Len(t, replies[thread.ID], 1)
	assert.Contains(t, replies[thread.ID][0].Body, "memory limit")
}

// A crashed server fails the turn it cut instead of asking it again.
func TestLiveSessions_RecoverCrashedDoesNotRetry(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, _, liveStore, ops := liveBoard(t)
	board.Crashed = true

	root := &model.Note{Channel: model.ChannelNotes, UserName: ops.Name, UserID: ops.ID, Body: "first", State: model.NoteWorking, WorkspaceID: "infra", Dir: "infra", RunID: "r-old"}
	assert.NoError(t, board.Notes.Create(ctx, root))
	question := &model.Note{ParentID: root.ID, UserName: ops.Name, UserID: ops.ID, Body: "keep going", State: model.NoteOpen}
	assert.NoError(t, board.Notes.Create(ctx, question))
	answer := &model.Note{ParentID: root.ID, UserName: "claude", Agent: "claude", RunID: "r-old", State: model.NoteWorking}
	assert.NoError(t, board.Notes.CreateAnswer(ctx, answer))
	assert.NoError(t, liveStore.Put(ctx, &model.LiveSession{ThreadID: root.ID, UserID: ops.ID, UserName: ops.Name, ClaudeSession: "s1", Dir: "infra", WorkspaceID: "infra", State: "active"}))
	assert.NoError(t, liveStore.Enqueue(ctx, &model.LiveTurn{ThreadID: root.ID, QuestionID: question.ID, AnswerID: answer.ID, UserID: ops.ID, UserName: ops.Name}))
	turns, err := liveStore.Turns(ctx, root.ID)
	assert.NoError(t, err)
	assert.NoError(t, liveStore.Turn(ctx, turns[0].ID))

	assert.NoError(t, board.Recover(ctx))
	time.Sleep(200 * time.Millisecond)
	_, err = os.Stat(filepath.Join(folder.HomeDir(board.Root, "infra"), "input.log"))
	assert.True(t, os.IsNotExist(err), "a crashed turn is not asked again")

	got, err := board.Notes.Get(ctx, root.ID)
	assert.NoError(t, err)
	assert.Equal(t, model.NoteFailed, got.State)
	assert.Equal(t, "r-old", got.RunID)

	saved, err := board.Notes.Get(ctx, answer.ID)
	assert.NoError(t, err)
	assert.Equal(t, model.NoteFailed, saved.State)
	assert.Equal(t, "r-old", saved.RunID, "the reply keeps the run the restart icon repeats")

	turns, err = liveStore.Turns(ctx, root.ID)
	assert.NoError(t, err)
	assert.Equal(t, "failed", turns[0].State)
	session, err := liveStore.Session(ctx, root.ID)
	assert.NoError(t, err)
	assert.Equal(t, "idle", session.State)
}

// stubbornClaude is a claude that ignores both EOF and TERM, so only a signal
// to its own process group stops it.
func stubbornClaude(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "claude")
	body := `#!/bin/sh
echo $$ > "$TASK_UI_LIVE_DIR/pid"
trap '' HUP TERM
while :; do sleep 1; done
`
	assert.NoError(t, os.WriteFile(path, []byte(body), 0o755))
	return path
}

// waitPID waits for a fake claude to write its pid.
func waitPID(t *testing.T, path string) int {
	t.Helper()
	for i := 0; i < 400; i++ {
		if data, err := os.ReadFile(path); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil && pid > 0 {
				return pid
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no pid at %s", path)
	return 0
}

// waitExit waits for a pid to be gone.
func waitExit(t *testing.T, pid int) {
	t.Helper()
	for i := 0; i < 400; i++ {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("pid %d is still alive", pid)
}
