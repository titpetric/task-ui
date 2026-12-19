package phpfront

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// Backups cross into PHP as named rows with their byte sizes.
func TestBackups(t *testing.T) {
	t.Parallel()
	out := backups([]BackupFile{{Name: "task-ui-20261219-100000.tgz", Size: 7}})
	assert.Equal(t, 1, out.Len())
	row := at(t, out, 0)
	name, _ := row.Get("name")
	size, _ := row.Get("size")
	assert.Equal(t, "task-ui-20261219-100000.tgz", name)
	assert.Equal(t, int64(7), size)
	assert.Equal(t, 0, backups(nil).Len())
}
