//go:build integration

package storage_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// TestLiveStorage keeps a thread's session, its state changes and the order of its turns.
func TestLiveStorage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	live := storage.NewLiveStorage(newDB(t))

	_, err := live.Session(ctx, "thread-a")
	assert.ErrorIs(t, err, storage.ErrNotFound)

	session := &model.LiveSession{ThreadID: "thread-a", UserID: "u1", UserName: "ann", ClaudeSession: "01session", Dir: "/src/a", WorkspaceID: "internal", State: "idle"}
	assert.NoError(t, live.Put(ctx, session))
	got, err := live.Session(ctx, "thread-a")
	assert.NoError(t, err)
	assert.Equal(t, "01session", got.ClaudeSession)
	assert.NotNil(t, got.CreatedAt)

	assert.NoError(t, live.SetState(ctx, "thread-a", "active", "going"))
	assert.NoError(t, live.Touch(ctx, "thread-a"))
	assert.NoError(t, live.Idle(ctx, "thread-a"))
	ids, err := live.SessionIDs(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"01session"}, ids)

	first := &model.LiveTurn{ThreadID: "thread-a", QuestionID: "q1", AnswerID: "a1", UserName: "ann"}
	assert.NoError(t, live.Enqueue(ctx, first))
	second := &model.LiveTurn{ThreadID: "thread-a", QuestionID: "q2", AnswerID: "a2", UserName: "ann"}
	assert.NoError(t, live.Enqueue(ctx, second))

	next, err := live.NextQueued(ctx, "thread-a")
	assert.NoError(t, err)
	assert.Equal(t, first.ID, next.ID)
	assert.NoError(t, live.Turn(ctx, first.ID))
	assert.NoError(t, live.Answered(ctx, first.ID, "uuid-1", ""))
	next, err = live.NextQueued(ctx, "thread-a")
	assert.NoError(t, err)
	assert.Equal(t, second.ID, next.ID)
	assert.NoError(t, live.Turn(ctx, second.ID))
	assert.NoError(t, live.FailSent(ctx, "thread-a", "restarted"))
	assert.NoError(t, live.Failed(ctx, second.ID, "restarted"))

	turns, err := live.Turns(ctx, "thread-a")
	assert.NoError(t, err)
	assert.Len(t, turns, 2)
	assert.Equal(t, "answered", turns[0].State)
	assert.Equal(t, "failed", turns[1].State)

	third := &model.LiveTurn{ThreadID: "thread-a", QuestionID: "q3", UserName: "ann"}
	assert.NoError(t, live.Enqueue(ctx, third))
	assert.NoError(t, live.Stopped(ctx, "thread-a"))
	assert.NoError(t, live.DeleteTurns(ctx, "thread-a"))
	assert.NoError(t, live.Delete(ctx, "thread-a"))
	_, err = live.Session(ctx, "thread-a")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}
