package app_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
)

// A workspace found under the root is named beside the rows that already name one.
func TestFrontHost_Workspaces(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "titpetric", "agent-data"), 0o755))

	host := &app.FrontHost{Root: root}
	assert.Equal(t, []string{"acme", "titpetric"}, host.Workspaces(context.Background(), []string{"acme"}))
}

// A file of a workspace's context reads back, and a name that leaves the folder reads nothing.
func TestFrontHost_Read(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	assert.NoError(t, folder.Ensure(root, "titpetric"))
	at := filepath.Join(root, "titpetric", "agent-data", "wiki", "README.md")
	assert.NoError(t, os.MkdirAll(filepath.Dir(at), 0o755))
	assert.NoError(t, os.WriteFile(at, []byte("# Wiki\n"), 0o644))

	host := &app.FrontHost{Root: root, Catalogue: app.NewCatalogue(root, true, nil)}
	assert.Equal(t, "# Wiki\n", host.Read(context.Background(), "titpetric/agent-data", "wiki/README.md"))
	assert.Equal(t, "", host.Read(context.Background(), "titpetric/agent-data", "../../etc/passwd"))
	assert.Equal(t, "", host.Read(context.Background(), "titpetric/agent-data", "wiki/missing.md"))
}
