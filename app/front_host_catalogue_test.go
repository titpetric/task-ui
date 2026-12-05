package app_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/internal/assert"
)

// A workspace found under the root is named beside the rows that already name one.
func TestFrontHost_Workspaces(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "titpetric", "agent-data"), 0o755))

	host := &app.FrontHost{Root: root}
	assert.Equal(t, []string{"acme", "titpetric"}, host.Workspaces(context.Background(), []string{"acme"}))
}
