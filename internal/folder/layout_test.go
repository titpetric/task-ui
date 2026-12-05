package folder_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/folder"
)

// A folder ID maps to its directory and back: a project of a workspace
// under <root>/<ws>/tree/<name>/tree, the workspace under its tree, the
// context at <root>/<ws>/agent-data, and a folder inside a project under
// the checkout.
func TestDirAndID(t *testing.T) {
	t.Parallel()
	named := []string{"malta"}
	root := filepath.FromSlash("/data")
	for _, c := range []struct{ id, dir string }{
		{"malta", "/data/malta/tree"},
		{"malta/dockerfiles", "/data/malta/tree/dockerfiles/tree"},
		{"malta/dockerfiles/task", "/data/malta/tree/dockerfiles/tree/task"},
		{"malta/agent-data", "/data/malta/agent-data"},
		{"malta/agent-data/skills", "/data/malta/agent-data/skills"},
	} {
		assert.Equal(t, filepath.FromSlash(c.dir), folder.Dir(root, named, c.id), c.id)
		id, ok := folder.ID(root, named, filepath.FromSlash(c.dir))
		assert.True(t, ok, c.dir)
		assert.Equal(t, c.id, id, c.dir)
	}
	for _, dir := range []string{"/data", "/data/malta", "/elsewhere", "/data/notes", "/data/malta/tree/dockerfiles", "/data/malta/notes"} {
		_, ok := folder.ID(root, named, filepath.FromSlash(dir))
		assert.False(t, ok, dir)
	}
}

func TestDirs(t *testing.T) {
	t.Parallel()
	root := filepath.FromSlash("/data")
	assert.Equal(t, filepath.FromSlash("/data/malta"), folder.WorkspaceDir(root, "malta"))
	assert.Equal(t, filepath.FromSlash("/data/malta/agent-data"), folder.AgentDataDir(root, "malta"))
	assert.Equal(t, filepath.FromSlash("/data/malta/tree"), folder.TreeDir(root, "malta"))
	assert.Equal(t, filepath.FromSlash("/data/malta/tree/apps"), folder.ProjectRootDir(root, "malta", "apps"))
	assert.Equal(t, filepath.FromSlash("/data/malta/tree/apps/tree"), folder.ProjectCheckoutDir(root, "malta", "apps"))
	assert.Equal(t, filepath.FromSlash("/data/malta/tree/apps/agent-data"), folder.ProjectAgentDataDir(root, "malta", "apps"))
	assert.Equal(t, filepath.FromSlash("/data/malta/tree/apps/tree/blog"), folder.ProjectDir(root, "malta", "apps/blog"))
	assert.Equal(t, filepath.FromSlash("/data/internal/git/w1.git"), folder.BareRepoDir("/data", "w", "1"))
	assert.Equal(t, "malta/agent-data", folder.HomeID("malta"))
}

// Split and Join tell a workspace apart from a project of _ by the
// named workspaces, and IsHome names the home folders and what is in them.
func TestSplitJoin(t *testing.T) {
	t.Parallel()
	named := []string{"malta"}
	ws, rel := folder.Split(named, "malta/dockerfiles/task")
	assert.Equal(t, "malta", ws)
	assert.Equal(t, "dockerfiles/task", rel)
	ws, rel = folder.Split(named, "apps/blog")
	assert.Equal(t, "internal", ws)
	assert.Equal(t, "apps/blog", rel)
	ws, rel = folder.Split(named, "malta")
	assert.Equal(t, "malta", ws)
	assert.Equal(t, "", rel)
	ws, rel = folder.Split(named, "internal")
	assert.Equal(t, "internal", ws)
	assert.Equal(t, "", rel)
	assert.Equal(t, "internal", folder.Join("internal", ""))
	assert.Equal(t, "apps", folder.Join("internal", "apps"))
	assert.Equal(t, "malta", folder.Join("malta", ""))
	assert.Equal(t, "malta/apps", folder.Join("malta", "apps"))
	assert.True(t, folder.IsHome(named, "malta/agent-data"))
	assert.True(t, folder.IsHome(named, "malta/agent-data/skills"))
	assert.False(t, folder.IsHome(named, "malta/agent-datas"))
	assert.False(t, folder.IsHome(named, "apps/agent-data"))
	assert.True(t, folder.Reserved("agent-data"))
	assert.True(t, folder.Reserved("tree"))
	assert.True(t, folder.Reserved("internal"))
	assert.True(t, folder.Reserved("_"))
	assert.False(t, folder.Reserved("agent-datas"))
}

// Workspace names the workspace a directory is in, and Ensure makes the
// two directories of one.
func TestWorkspaceEnsure(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	assert.NoError(t, folder.Ensure(root, "internal"))
	assert.NoError(t, folder.Ensure(root, "malta"))
	for _, dir := range []string{"agent-data", "tree", "malta/agent-data", "malta/tree"} {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(dir)))
		assert.NoError(t, err, dir)
		assert.True(t, info.IsDir(), dir)
	}
	ws, ok := folder.Workspace(root, []string{"malta"}, filepath.Join(root, "malta", "tree", "apps", "tree"))
	assert.True(t, ok)
	assert.Equal(t, "malta", ws)
	ws, ok = folder.Workspace(root, []string{"malta"}, filepath.Join(root, "tree", "apps", "tree"))
	assert.True(t, ok)
	assert.Equal(t, "internal", ws)
	_, ok = folder.Workspace(root, nil, filepath.Dir(root))
	assert.False(t, ok)
}
