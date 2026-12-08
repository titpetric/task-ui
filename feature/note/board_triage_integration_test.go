//go:build integration

package note_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/note"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// A failed run a user started opens one triage thread, as that user.
func TestBoard_TriageFailureThread(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	board, runs, ops := askingBoard(t)
	run := &model.Run{Folder: "infra", Job: "build", UserID: ops.ID, UserName: ops.Name, State: model.StateFailed, ExitCode: 2}
	assert.NoError(t, runs.Create(ctx, run))

	events, cancel := board.Events.Subscribe(note.Topic)
	defer cancel()
	thread, err := board.TriageFailure(ctx, ops, run.ID)
	assert.NoError(t, err)
	assert.Equal(t, note.FailureQuestion, thread.Body)
	assert.Equal(t, "failure", thread.Origin)
	assert.Equal(t, run.ID, thread.AboutRunID)
	settles(t, events, thread.ID)

	again, err := board.TriageFailure(ctx, ops, run.ID)
	assert.NoError(t, err)
	assert.Equal(t, thread.ID, again.ID)

	prompts, err := board.Notes.List(ctx, storage.NoteFilter{Prompts: true, AboutRunID: run.ID})
	assert.NoError(t, err)
	assert.Len(t, prompts, 1, "one triage a run")
}
