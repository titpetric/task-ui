package search

import (
	"io/fs"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestMigrations holds the three tables the indexer writes.
func TestMigrations(t *testing.T) {
	names, err := fs.Glob(Migrations(), "schema/*.up.sql")
	assert.NoError(t, err)
	assert.Equal(t, []string{"schema/search.up.sql"}, names)
}
