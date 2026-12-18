package ask

import (
	"io/fs"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestMigrations holds the ask tables as one baseline.
func TestMigrations(t *testing.T) {
	t.Parallel()
	names, err := fs.Glob(Migrations(), "schema/*.up.sql")
	assert.NoError(t, err)
	assert.Equal(t, []string{"schema/000_ask.up.sql"}, names)
}
