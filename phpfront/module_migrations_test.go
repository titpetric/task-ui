package phpfront_test

import (
	"io/fs"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/phpfront"
)

// The instance schema is one baseline, and the embed carries nothing else.
func TestModuleMigrations(t *testing.T) {
	t.Parallel()
	files, err := fs.Glob(phpfront.ModuleMigrations(), "schema/*.up.sql")
	assert.NoError(t, err)
	assert.Equal(t, []string{"schema/000_schema.up.sql"}, files)
}
