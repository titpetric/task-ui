package migration_test

import (
	"testing"

	"github.com/titpetric/task-ui/internal/migration"
)

func TestOptions(t *testing.T) {
	t.Parallel()
	if (migration.Options{}).Root != "" {
		t.Fatal("zero options name a root")
	}
}
