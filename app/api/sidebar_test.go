package api_test

import (
	"encoding/json"
	"testing"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/internal/assert"
)

// The page posts the links in order and the switch value of each link.
func TestSidebarRequest(t *testing.T) {
	t.Parallel()
	var req api.SidebarRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"items":["/","/runs"],"shown":{"/runs":false}}`), &req))
	assert.Equal(t, []string{"/", "/runs"}, req.Items)
	assert.False(t, req.Shown["/runs"])
}

// A row of the answer names its link and what a reader sees of it.
func TestSidebarView(t *testing.T) {
	t.Parallel()
	var view api.SidebarView
	assert.NoError(t, json.Unmarshal([]byte(`{"kind":"view","href":"/","title":"Dashboard","icon":"grid","position":0,"hidden":false}`), &view))
	assert.Equal(t, "/", view.Href)
	assert.Equal(t, "Dashboard", view.Title)
}
