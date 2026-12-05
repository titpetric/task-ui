package runner_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/runner"
)

// A request with no workspaces known takes no workspace ID.
func TestManager_WorkspaceID(t *testing.T) {
	t.Parallel()
	m := runner.New(runner.Options{})
	assert.Equal(t, "", m.WorkspaceID(context.Background(), runner.Request{}))
	assert.Equal(t, "", m.WorkspaceID(context.Background(), runner.Request{NoWorkspace: true}))
}
