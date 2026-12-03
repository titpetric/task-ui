package app

import (
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A start finds the previous process's marker, so the crash flag is the
// marker's presence; a clean clear leaves the next start clean.
func TestMarkRunning(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "run.state")
	crashed, err := markRunning(path)
	assert.NoError(t, err)
	assert.False(t, crashed, "a first start has no marker")

	crashed, err = markRunning(path)
	assert.NoError(t, err)
	assert.True(t, crashed, "a second start finds the first")

	assert.NoError(t, clearRunning(path))
	assert.NoError(t, clearRunning(path), "clearing an absent marker is no error")

	crashed, err = markRunning(path)
	assert.NoError(t, err)
	assert.False(t, crashed, "a clean shutdown reads as clean")
}
