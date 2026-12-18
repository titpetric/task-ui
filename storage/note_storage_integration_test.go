//go:build integration

package storage_test

import (
	"context"
	"testing"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// A note keeps its mentions; the board lists threads newest first, by
// channel, mention and state, and the replies come with them.
func TestNoteStorage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))

	assert.Error(t, notes.Create(ctx, &model.Note{UserName: "ops", Body: "  "}))
	task := &model.Note{UserName: "ops", Body: "@claude update the weather job", State: model.NoteOpen}
	assert.NoError(t, notes.Create(ctx, task))
	assert.Equal(t, model.ChannelNotes, task.Channel)
	assert.True(t, task.Mentioned("claude"))
	other := &model.Note{UserName: "ops", Body: "@alice have a look"}
	assert.NoError(t, notes.Create(ctx, other))
	chat := &model.Note{Channel: "chat", UserName: "alice", Body: "hello"}
	assert.NoError(t, notes.Create(ctx, chat))
	reply := &model.Note{UserName: "claude", Body: "done", ParentID: task.ID}
	assert.NoError(t, notes.Create(ctx, reply))

	board, err := notes.List(ctx, storage.NoteFilter{Channel: model.ChannelNotes})
	assert.NoError(t, err)
	assert.Len(t, board, 2)
	assert.Equal(t, other.ID, board[0].ID, "newest first")

	byAlice, _ := notes.List(ctx, storage.NoteFilter{UserName: "alice"})
	assert.Len(t, byAlice, 1)
	assert.Equal(t, chat.ID, byAlice[0].ID)

	mine, _ := notes.List(ctx, storage.NoteFilter{Mention: "claude", State: model.NoteOpen})
	assert.Len(t, mine, 1)
	assert.Equal(t, task.ID, mine[0].ID)

	replies, err := notes.Replies(ctx, []string{task.ID, other.ID})
	assert.NoError(t, err)
	assert.Len(t, replies[task.ID], 1)
	assert.Len(t, replies[other.ID], 0)
	empty, _ := notes.Replies(ctx, nil)
	assert.Len(t, empty, 0)

	assert.NoError(t, notes.SetState(ctx, task.ID, model.NoteWorking, "run1"))
	assert.NoError(t, notes.SetState(ctx, task.ID, model.NoteDone, ""))
	got, err := notes.Get(ctx, task.ID)
	assert.NoError(t, err)
	assert.Equal(t, model.NoteDone, got.State)
	assert.Equal(t, "run1", got.RunID, "kept")
	byRun, err := notes.ByRun(ctx, "run1")
	assert.NoError(t, err)
	assert.Equal(t, task.ID, byRun.ID)
	assert.NoError(t, notes.Answer(ctx, reply.ID, "done again", "", "run2"))
	byReply, err := notes.ByRun(ctx, "run2")
	assert.NoError(t, err)
	assert.Equal(t, task.ID, byReply.ID, "a reply's run finds its thread")
	_, err = notes.ByRun(ctx, "")
	assert.ErrorIs(t, err, storage.ErrNotFound)
	_, err = notes.ByRun(ctx, "missing")
	assert.ErrorIs(t, err, storage.ErrNotFound)
	assert.ErrorIs(t, notes.SetState(ctx, "missing", model.NoteDone, ""), storage.ErrNotFound)
	assert.NoError(t, notes.Release(ctx, task.ID, model.NoteWorking))
	got, _ = notes.Get(ctx, task.ID)
	assert.Equal(t, model.NoteWorking, got.State)
	assert.Equal(t, "", got.RunID, "let go")

	assert.NoError(t, notes.Delete(ctx, task.ID))
	_, err = notes.Get(ctx, reply.ID)
	assert.ErrorIs(t, err, storage.ErrNotFound, "the replies go too")
	_, err = notes.ByRun(ctx, "run1")
	assert.ErrorIs(t, err, storage.ErrNotFound, "and the run finds nothing")
	left, _ := notes.List(ctx, storage.NoteFilter{Threads: true})
	assert.Len(t, left, 2, "the board note and the chat stay; the deleted thread is out")
	for _, row := range left {
		assert.NotEqual(t, task.ID, row.ID)
	}
}

// Thread filters match the opening comment and project.
func TestNoteStorage_Filters(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))
	first := &model.Note{UserName: "ops", Body: "the weather job", ProjectID: "p1"}
	second := &model.Note{UserName: "ops", Body: "the deploy job", ProjectID: "p2"}
	assert.NoError(t, notes.Create(ctx, first))
	assert.NoError(t, notes.Create(ctx, second))

	found, err := notes.List(ctx, storage.NoteFilter{Query: "weather"})
	assert.NoError(t, err)
	assert.Len(t, found, 1)
	assert.Equal(t, first.ID, found[0].ID)
	found, err = notes.List(ctx, storage.NoteFilter{ProjectID: "p2"})
	assert.NoError(t, err)
	assert.Len(t, found, 1)
	assert.Equal(t, second.ID, found[0].ID)
}

// A restart drops the reply it names and every comment after it, and leaves the thread and the messages before it.
func TestNoteStorage_Restart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))
	thread := &model.Note{UserName: "ops", Body: "a thread", State: model.NoteOpen}
	assert.NoError(t, notes.Create(ctx, thread))
	first := &model.Note{UserName: "claude", Body: "first", ParentID: thread.ID, Agent: "claude", RunID: "r1"}
	assert.NoError(t, notes.Create(ctx, first))
	assert.NoError(t, notes.Create(ctx, &model.Note{UserName: "ops", Body: "again", ParentID: thread.ID}))
	last := &model.Note{UserName: "claude", Body: "second", ParentID: thread.ID, Agent: "claude", RunID: "r2"}
	assert.NoError(t, notes.Create(ctx, last))

	removed, err := notes.Restart(ctx, thread.ID, first.ID)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), removed)

	replies, err := notes.Replies(ctx, []string{thread.ID})
	assert.NoError(t, err)
	assert.Len(t, replies[thread.ID], 0)
	_, err = notes.Get(ctx, first.ID)
	assert.ErrorIs(t, err, storage.ErrNotFound)
	_, err = notes.Get(ctx, last.ID)
	assert.ErrorIs(t, err, storage.ErrNotFound)
	_, err = notes.Get(ctx, thread.ID)
	assert.NoError(t, err, "the thread stays")

	removed, err = notes.Restart(ctx, thread.ID, "missing")
	assert.NoError(t, err)
	assert.Equal(t, int64(0), removed, "a reply of no thread removes nothing")
}

// Delete keeps the rows for retention, and Purge is what frees them.
func TestNoteStorage_Purge(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))
	task := &model.Note{UserName: "ops", Body: "a thread", WorkspaceID: "ws1", Dir: "malta"}
	assert.NoError(t, notes.Create(ctx, task))
	assert.NoError(t, notes.Create(ctx, &model.Note{UserName: "claude", Body: "done", ParentID: task.ID}))
	assert.NoError(t, notes.Delete(ctx, task.ID))

	threads, err := notes.Threads(ctx)
	assert.NoError(t, err)
	assert.Len(t, threads, 1, "a deleted thread still ages out")

	assert.NoError(t, notes.Purge(ctx, task.ID))
	threads, err = notes.Threads(ctx)
	assert.NoError(t, err)
	assert.Len(t, threads, 0)
}

// A prompt is a note with a workspace: the board's listing leaves it out,
// and the prompts' listing narrows by workspace and place, or by the
// run a prompt asks about.
func TestNoteStorage_Prompts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))
	assert.NoError(t, notes.Create(ctx, &model.Note{UserName: "ops", Body: "a note"}))
	here := &model.Note{UserName: "admin", Body: "what builds here", State: model.NoteOpen, WorkspaceID: "ws1", Dir: "malta"}
	assert.NoError(t, notes.Create(ctx, here))
	assert.NoError(t, notes.Create(ctx, &model.Note{UserName: "admin", Body: "and here", State: model.NoteOpen, WorkspaceID: "ws1", Dir: "malta/dockerfiles"}))

	board, _ := notes.List(ctx, storage.NoteFilter{State: model.NoteOpen})
	assert.Len(t, board, 0)
	all, _ := notes.List(ctx, storage.NoteFilter{Prompts: true})
	assert.Len(t, all, 2)
	mine, _ := notes.List(ctx, storage.NoteFilter{Prompts: true, WorkspaceID: "ws1", Dir: "malta"})
	assert.Len(t, mine, 1)
	assert.Equal(t, here.ID, mine[0].ID)
	none, _ := notes.List(ctx, storage.NoteFilter{Prompts: true, WorkspaceID: "ws2"})
	assert.Len(t, none, 0)

	// A prompt about a run lists by the run.
	about := &model.Note{UserName: "admin", Body: "why did it fail", State: model.NoteOpen, WorkspaceID: "ws1", Dir: "malta", AboutRunID: "run1"}
	assert.NoError(t, notes.Create(ctx, about))
	mine, _ = notes.List(ctx, storage.NoteFilter{Prompts: true, Dir: "malta"})
	assert.Len(t, mine, 1)
	assert.Equal(t, here.ID, mine[0].ID)
	run, _ := notes.List(ctx, storage.NoteFilter{Prompts: true, AboutRunID: "run1"})
	assert.Len(t, run, 1)
	assert.Equal(t, about.ID, run[0].ID)
	runs, _ := notes.List(ctx, storage.NoteFilter{Prompts: true, AboutRunIDs: []string{"run0", "run1"}})
	assert.Len(t, runs, 1)
	assert.Equal(t, about.ID, runs[0].ID)
	all, _ = notes.List(ctx, storage.NoteFilter{Prompts: true})
	assert.Len(t, all, 3)

	// A workflow run's prompt lists by the workflow run.
	flow := &model.Note{UserName: "admin", Body: "summarize", State: model.NoteOpen, WorkspaceID: "ws1", Dir: "malta", AboutWorkflowRunID: "wr1"}
	assert.NoError(t, notes.Create(ctx, flow))
	mine, _ = notes.List(ctx, storage.NoteFilter{Prompts: true, Dir: "malta"})
	assert.Len(t, mine, 1)
	assert.Equal(t, here.ID, mine[0].ID)
	wr, _ := notes.List(ctx, storage.NoteFilter{Prompts: true, AboutWorkflowRunID: "wr1"})
	assert.Len(t, wr, 1)
	assert.Equal(t, flow.ID, wr[0].ID)
	assert.Equal(t, "wr1", wr[0].AboutWorkflowRunID)
}

// Answer rewrites a reply in place, with its state and run, and marks
// nothing edited.
func TestNoteStorage_Answer(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))
	posted := &model.Note{UserName: "ops", Body: "have a look"}
	assert.NoError(t, notes.Create(ctx, posted))
	assert.Nil(t, posted.EditedAt)

	got, err := notes.Get(ctx, posted.ID)
	assert.NoError(t, err)
	assert.Equal(t, "have a look", got.Body)

	reply := &model.Note{UserName: "claude", Body: "first", ParentID: posted.ID, RunID: "r1"}
	assert.NoError(t, notes.Create(ctx, reply))
	assert.NoError(t, notes.Answer(ctx, reply.ID, "first", model.NoteWorking, ""))
	got, _ = notes.Get(ctx, reply.ID)
	assert.Equal(t, model.NoteWorking, got.State)
	assert.Equal(t, "r1", got.RunID)
	assert.NoError(t, notes.Answer(ctx, reply.ID, "second", "", "r2"))
	got, _ = notes.Get(ctx, reply.ID)
	assert.Equal(t, "second", got.Body)
	assert.Equal(t, "", got.State)
	assert.Equal(t, "r2", got.RunID)
	assert.Nil(t, got.EditedAt, "an answer run again is no edit")
	assert.ErrorIs(t, notes.Answer(ctx, "missing", "x", "", ""), storage.ErrNotFound)
}

// A filter by area lists an area's prompts; a filter by place leaves
// them out.
func TestNoteStorage_Area(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))
	assert.NoError(t, notes.Create(ctx, &model.Note{UserName: "ops", Body: "build one", WorkspaceID: "_", Dir: "_", Area: model.AreaWorkflows}))
	assert.NoError(t, notes.Create(ctx, &model.Note{UserName: "ops", Body: "a root prompt", WorkspaceID: "_", Dir: "_"}))
	area, err := notes.List(ctx, storage.NoteFilter{Prompts: true, Area: model.AreaWorkflows})
	assert.NoError(t, err)
	assert.Len(t, area, 1)
	assert.Equal(t, "build one", area[0].Body)
	root, _ := notes.List(ctx, storage.NoteFilter{Prompts: true, Dir: "_"})
	assert.Len(t, root, 1)
	assert.Equal(t, "a root prompt", root[0].Body)
}

// Threads lists the prompt threads, the notes with a workspace, by
// their last reply, oldest first, an open or working instruction among
// their notes marked; the board's notes are not among them. The threads
// about a run, and those of a workflow run's prompts, go with their
// replies.
func TestNoteStorage_Threads(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newDB(t)
	notes := storage.NewNoteStorage(db)
	board := &model.Note{UserName: "ops", Body: "@claude look", State: model.NoteOpen}
	assert.NoError(t, notes.Create(ctx, board))
	quiet := &model.Note{UserName: "ops", Body: "why", WorkspaceID: model.Default, Dir: "infra"}
	assert.NoError(t, notes.Create(ctx, quiet))
	busy := &model.Note{UserName: "ops", Body: "fix it", WorkspaceID: model.Default, Dir: "infra", State: model.NoteOpen, AboutRunID: "run1"}
	assert.NoError(t, notes.Create(ctx, busy))
	flow := &model.Note{UserName: "ops", Body: "summarise", WorkspaceID: model.Default, AboutWorkflowRunID: "flow1"}
	assert.NoError(t, notes.Create(ctx, flow))
	reply := &model.Note{UserName: "claude", Body: "because", ParentID: quiet.ID, WorkspaceID: model.Default}
	assert.NoError(t, notes.Create(ctx, reply))
	later := time.Now().Add(time.Hour).UTC()
	_, err := db.ExecContext(ctx, "UPDATE comment SET created_at = ? WHERE id = ?", later, reply.ID)
	assert.NoError(t, err)
	flowReply := &model.Note{UserName: "claude", Body: "it shipped", ParentID: flow.ID, WorkspaceID: model.Default, AboutWorkflowRunID: "flow1"}
	assert.NoError(t, notes.Create(ctx, flowReply))

	threads, err := notes.Threads(ctx)
	assert.NoError(t, err)
	assert.Len(t, threads, 3, "the board's note is no thread")
	assert.Equal(t, busy.ID, threads[0].ID)
	assert.True(t, threads[0].Open)
	assert.Equal(t, flow.ID, threads[1].ID)
	assert.Equal(t, quiet.ID, threads[2].ID, "its reply came last")
	assert.False(t, threads[2].Open)
	assert.Equal(t, later.Truncate(time.Millisecond), threads[2].LastAt.UTC().Truncate(time.Millisecond))

	assert.NoError(t, notes.DeleteAboutRun(ctx, "run1"))
	_, err = notes.Get(ctx, busy.ID)
	assert.ErrorIs(t, err, storage.ErrNotFound)
	assert.NoError(t, notes.DeleteAboutWorkflowRun(ctx, "flow1"))
	_, err = notes.Get(ctx, flowReply.ID)
	assert.ErrorIs(t, err, storage.ErrNotFound)
	threads, _ = notes.Threads(ctx)
	assert.Len(t, threads, 1)
	_, err = notes.Get(ctx, board.ID)
	assert.NoError(t, err)
}

// Feed lists prompts and board notes, never chats, with their reply count
// and newest activity, and narrows by workspace, place, user and text.
func TestNoteStorage_Feed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))

	working := &model.Note{UserName: "ops", Body: "fix the deploy", WorkspaceID: "ws1", Dir: "ws1/app", State: model.NoteWorking, RunID: "run1"}
	assert.NoError(t, notes.Create(ctx, working))
	assert.NoError(t, notes.Create(ctx, &model.Note{UserName: "claude", Body: "on it", ParentID: working.ID}))
	finished := &model.Note{UserName: "ops", Body: "why did the build fail", WorkspaceID: "ws2", Dir: "ws2/site"}
	assert.NoError(t, notes.Create(ctx, finished))
	assert.NoError(t, notes.SetState(ctx, finished.ID, model.NoteDone, "run2"))
	board := &model.Note{UserName: "alice", Body: "deploy notes"}
	assert.NoError(t, notes.Create(ctx, board))
	assert.NoError(t, notes.Create(ctx, &model.Note{Channel: "chat", UserName: "alice", Body: "hello"}))

	all, err := notes.Feed(ctx, storage.ConversationFilter{})
	assert.NoError(t, err)
	assert.Len(t, all, 3, "the chat is not a thread of the feed")
	for _, row := range all {
		if row.ID == working.ID {
			assert.Equal(t, 1, row.Messages)
			assert.NotEqual(t, "", row.LastAt)
		}
	}

	live, err := notes.Feed(ctx, storage.ConversationFilter{Live: true})
	assert.NoError(t, err)
	assert.Len(t, live, 2, "the working and the just finished thread")
	for _, row := range live {
		assert.NotEqual(t, board.ID, row.ID)
	}

	place, _ := notes.Feed(ctx, storage.ConversationFilter{Folder: "ws1/app"})
	assert.Len(t, place, 1)
	assert.Equal(t, working.ID, place[0].ID)
	mine, _ := notes.Feed(ctx, storage.ConversationFilter{UserName: "alice"})
	assert.Len(t, mine, 1)
	assert.Equal(t, board.ID, mine[0].ID)
	words, _ := notes.Feed(ctx, storage.ConversationFilter{Query: "build"})
	assert.Len(t, words, 1)
	assert.Equal(t, finished.ID, words[0].ID)
}

// A thread keeps the agent its runs answer as; a reply refuses the change.
func TestNoteStorage_SetAgent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))

	thread := &model.Note{UserName: "ops", Body: "ask", WorkspaceID: "ws1"}
	assert.NoError(t, notes.Create(ctx, thread))
	assert.NoError(t, notes.SetAgent(ctx, thread.ID, "consuela"))
	fresh, err := notes.Get(ctx, thread.ID)
	assert.NoError(t, err)
	assert.Equal(t, "consuela", fresh.Agent)

	reply := &model.Note{UserName: "ops", Body: "follow", ParentID: thread.ID}
	assert.NoError(t, notes.Create(ctx, reply))
	assert.ErrorIs(t, notes.SetAgent(ctx, reply.ID, "claude"), storage.ErrNotFound)
}

// Every method returns the driver's error.
func TestNoteStorage_Closed(t *testing.T) {
	t.Parallel()
	notes := storage.NewNoteStorage(closedDB(t))
	ctx := context.Background()

	assert.ErrorContains(t, notes.Create(ctx, &model.Note{UserName: "alice", Body: "hello"}), errClosed)
	_, err := notes.Get(ctx, "n1")
	assert.ErrorContains(t, err, errClosed)
	_, err = notes.ByRun(ctx, "r1")
	assert.ErrorContains(t, err, errClosed)
	_, err = notes.List(ctx, storage.NoteFilter{})
	assert.ErrorContains(t, err, errClosed)
	_, err = notes.Feed(ctx, storage.ConversationFilter{})
	assert.ErrorContains(t, err, errClosed)
	_, err = notes.Replies(ctx, []string{"n1"})
	assert.ErrorContains(t, err, errClosed)
	_, err = notes.Threads(ctx)
	assert.ErrorContains(t, err, errClosed)
	assert.ErrorContains(t, notes.SetState(ctx, "n1", model.NoteWorking, "r1"), errClosed)
	assert.ErrorContains(t, notes.SetAgent(ctx, "n1", "claude"), errClosed)
	assert.ErrorContains(t, notes.Release(ctx, "n1", model.NoteOpen), errClosed)
	assert.ErrorContains(t, notes.Answer(ctx, "n1", "hello", "", "r1"), errClosed)
	assert.ErrorContains(t, notes.Delete(ctx, "n1"), errClosed)
	assert.ErrorContains(t, notes.Purge(ctx, "n1"), errClosed)
}

// A note needs some text, whichever call puts it there. A change to a
// missing note is ErrNotFound.
func TestNoteStorage_Refuses(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))

	limited, err := notes.List(ctx, storage.NoteFilter{Limit: 1})
	assert.NoError(t, err)
	assert.Len(t, limited, 0)

	assert.ErrorContains(t, notes.Answer(ctx, "n1", "\n", "", ""), "needs some text")
	assert.ErrorIs(t, notes.Answer(ctx, "nope", "hello", "", ""), storage.ErrNotFound)
	assert.ErrorIs(t, notes.SetState(ctx, "nope", model.NoteWorking, ""), storage.ErrNotFound)

	_, err = notes.ByRun(ctx, "")
	assert.ErrorIs(t, err, storage.ErrNotFound)
	_, err = notes.ByRun(ctx, "nope")
	assert.ErrorIs(t, err, storage.ErrNotFound)
	replies, err := notes.Replies(ctx, nil)
	assert.NoError(t, err)
	assert.Len(t, replies, 0)
	assert.NoError(t, notes.DeleteAboutRun(ctx, "r1"))
	assert.NoError(t, notes.DeleteAboutWorkflowRun(ctx, "w1"))
}

// A run's answer is a reply that starts empty, takes its run while it works
// and its text when it ends.
func TestNoteStorage_CreateAnswer(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	notes := storage.NewNoteStorage(newDB(t))
	root := &model.Note{UserName: "ops", Body: "why did it fail"}
	assert.NoError(t, notes.Create(ctx, root))

	answer := &model.Note{UserName: "claude", ParentID: root.ID, State: model.NoteWorking, Agent: "claude"}
	assert.NoError(t, notes.CreateAnswer(ctx, answer))
	assert.NotEqual(t, "", answer.ID)

	replies, err := notes.Replies(ctx, []string{root.ID})
	assert.NoError(t, err)
	assert.Len(t, replies[root.ID], 1)
	assert.Equal(t, "", replies[root.ID][0].Body)

	assert.NoError(t, notes.SetState(ctx, answer.ID, model.NoteWorking, "run1"))
	assert.NoError(t, notes.Answer(ctx, answer.ID, "the answer", "", "run1"))
	got, err := notes.Get(ctx, answer.ID)
	assert.NoError(t, err)
	assert.Equal(t, "the answer", got.Body)
	assert.Equal(t, "run1", got.RunID)
	assert.Equal(t, "", got.State)

	// A run that answered over MCP leaves no empty reply behind.
	spare := &model.Note{UserName: "claude", ParentID: root.ID, State: model.NoteWorking}
	assert.NoError(t, notes.CreateAnswer(ctx, spare))
	assert.NoError(t, notes.Remove(ctx, spare.ID))
	_, err = notes.Get(ctx, spare.ID)
	assert.ErrorIs(t, err, storage.ErrNotFound)
	assert.ErrorIs(t, notes.Remove(ctx, answer.ID), storage.ErrNotFound, "an answer with text stays")
}
