package api_test

import (
	"encoding/json"
	"testing"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/internal/assert"
)

// A secret's view carries the workspace its scope belongs to.
func TestSecretView(t *testing.T) {
	t.Parallel()
	body, err := json.Marshal(api.SecretView{ID: "s1", Scope: "workspace:malta", WorkspaceID: "w1", Name: "TOKEN", IsSecret: true, Reads: 2})
	assert.NoError(t, err)
	var view map[string]any
	assert.NoError(t, json.Unmarshal(body, &view))
	assert.Equal(t, "w1", view["workspace_id"])

	var req api.SecretRequest
	assert.NoError(t, json.Unmarshal([]byte(`{"scope":"workspace:malta","name":"TOKEN"}`), &req))
	assert.Equal(t, "workspace:malta", req.Scope)
	assert.Equal(t, "TOKEN", req.Name)
}
