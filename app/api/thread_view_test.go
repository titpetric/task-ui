package api_test

import (
	"encoding/json"
	"testing"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// A thread's view carries the thread's fields and its replies.
func TestThreadView(t *testing.T) {
	t.Parallel()
	view := api.ThreadView{Note: model.Note{ID: "n1", Body: "hi"}, Replies: []model.Note{{ID: "r1", Body: "hello"}}}
	data, err := json.Marshal(view)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"id":"n1"`)
	assert.Contains(t, string(data), `"replies":[{"id":"r1"`)
}
