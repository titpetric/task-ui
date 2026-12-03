package api_test

import (
	"encoding/json"
	"testing"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/internal/assert"
)

// A clone names the repository, the folder and, when given, the workspace.
func TestProjectCloneRequest(t *testing.T) {
	t.Parallel()
	var req api.ProjectCloneRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"url":"file:///w.git","id":"blog","workspace":"malta","recursive":false}`), &req))
	assert.Equal(t, "file:///w.git", req.URL)
	assert.Equal(t, "blog", req.ID)
	assert.Equal(t, "malta", req.Workspace)
	assert.False(t, *req.Recursive)
}

// An edit carries the fields it changes and leaves the ones it omits alone.
func TestProjectRequest(t *testing.T) {
	t.Parallel()
	var req api.ProjectRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"title":"Blog","workspace":"malta","sidebar":false}`), &req))
	assert.Equal(t, "Blog", req.Title)
	assert.Equal(t, "malta", *req.Workspace)
	assert.False(t, *req.Sidebar)
	assert.Nil(t, req.Recursive)
}
