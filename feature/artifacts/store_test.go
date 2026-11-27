package artifactstore

import (
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A store names a directory that is not a repository until the first ingest.
func TestStore(t *testing.T) {
	t.Parallel()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree")}
	assert.False(t, store.exists(), "a store starts without a repository")
}

// A path of the tree resolves under its directory, and a climbing one does not.
func TestStore_Path(t *testing.T) {
	t.Parallel()
	store := &Store{Dir: filepath.Join(t.TempDir(), "tree")}
	path, err := store.Path("dir/one.txt")
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(store.Dir, "dir", "one.txt"), path)

	_, err = store.Path("../one.txt")
	assert.ErrorIs(t, err, ErrNotFound)
}
