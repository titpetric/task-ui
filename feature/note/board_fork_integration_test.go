//go:build integration

package note_test

import (
	"context"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/note"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// forkPeople adds the agents a branch names and a user who is none.
func forkPeople(t *testing.T, board *note.Board) map[string]*model.User {
	t.Helper()
	ctx := context.Background()
	people := map[string]*model.User{
		"claude":   {Name: "claude", Role: model.RoleRunner, Mcp: true, AgentReply: true},
		"consuela": {Name: "consuela", Role: model.RoleRunner, Mcp: true, AgentReply: true},
		"alice":    {Name: "alice", Role: model.RoleRunner},
	}
	for _, user := range people {
		assert.NoError(t, board.Users.Create(ctx, user))
	}
	return people
}

// branches returns the threads that forked out of a thread, oldest first.
func branches(t *testing.T, notes *storage.NoteStorage, id string) []model.Note {
	t.Helper()
	all, err := notes.List(context.Background(), storage.NoteFilter{Threads: true, Limit: 100})
	assert.NoError(t, err)
	var out []model.Note
	for _, row := range all {
		if row.ForkOf == id {
			out = append([]model.Note{row}, out...)
		}
	}
	return out
}

// A message naming another agent starts that agent in a thread of its own,
// with the last reply quoted and a link back, and leaves the thread's agent
// out of it.
func TestBoard_BranchOnMention(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, _, ops := askingBoard(t)
	people := forkPeople(t, board)

	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()
	thread, err := board.AskAs(ctx, ops, "", "infra", "build the site", note.Spoken{}, "claude", "")
	assert.NoError(t, err)
	settles(t, events, thread.ID)

	_, err = board.Ask(ctx, ops, thread.ID, "", "@consuela take the database", note.Spoken{})
	assert.NoError(t, err)

	forks := branches(t, board.Notes, thread.ID)
	assert.Len(t, forks, 1)
	assert.Equal(t, "consuela", forks[0].Agent)
	assert.Equal(t, model.NoteOpen, forks[0].State)
	assert.Contains(t, forks[0].Body, "@consuela take the database")
	assert.Contains(t, forks[0].Body, ">", "the last reply is quoted under the branch")
	assert.Equal(t, []string{"consuela"}, answers(t, board.Notes, forks[0].ID), "the named agent answers the branch")
	assert.Equal(t, []string{"claude", "ops"}, answers(t, board.Notes, thread.ID), "the thread's agent is not asked again")
	view, err := board.Conversation(ctx, forks[0].ID)
	assert.NoError(t, err)
	assert.Equal(t, thread.ID, view.Fork.ID, "the branch links back to the thread")

	// An agent's own reply that names another agent branches too.
	_, err = board.Post(ctx, people["claude"], thread.ID, "@consuela the logs are in artifacts")
	assert.NoError(t, err)
	forks = branches(t, board.Notes, thread.ID)
	assert.Len(t, forks, 2)
	assert.Equal(t, "consuela", forks[1].Agent)
	assert.Contains(t, forks[1].Body, "@consuela the logs are in artifacts")

	// A message naming no agent starts nothing, and waits for the person.
	_, err = board.Post(ctx, ops, thread.ID, "@alice have a look")
	assert.NoError(t, err)
	assert.Len(t, branches(t, board.Notes, thread.ID), 2)
	assert.Equal(t, []string{"claude", "ops", "claude", "ops"}, answers(t, board.Notes, thread.ID))
}
