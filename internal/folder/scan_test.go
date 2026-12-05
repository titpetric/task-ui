package folder_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
)

// A directory under the root with a home or a src is a workspace, a known name is listed once, and the rest is not.
func TestScanWorkspaces(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, dir := range []string{"agent-data", "tree", "acme/tree", "titpetric/agent-data", "titpetric/tree/task-ui", "plain", "bad name/tree"} {
		assert.NoError(t, os.MkdirAll(filepath.Join(root, dir), 0o755))
	}

	assert.Equal(t, []string{"acme", "titpetric"}, folder.ScanWorkspaces(root, []string{"acme"}))
	assert.Equal(t, []string{"acme"}, folder.ScanWorkspaces(filepath.Join(root, "missing"), []string{"acme"}))
}
