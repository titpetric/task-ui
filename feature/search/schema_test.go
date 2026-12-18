package search

import (
	"io/fs"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestMigrations holds the three tables the indexer writes as one baseline.
func TestMigrations(t *testing.T) {
	names, err := fs.Glob(Migrations(), "schema/*.up.sql")
	assert.NoError(t, err)
	assert.Equal(t, []string{"schema/000_search.up.sql"}, names)
}
