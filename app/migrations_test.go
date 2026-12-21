package app_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/internal/assert"
)

// migrations is every migration of the instance, in the order a run applies
// them. Each owner keeps one baseline, so an instance records one name per
// owner and every statement is CREATE ... IF NOT EXISTS: a database that
// applied the old names still takes the baseline without a second table.
//
// A rename here re-runs a migration on every instance that already applied it.
// A file's recorded name is its name in this list: moving a migration between
// owners changes nothing, while renaming its file, or letting two owners
// collide on one base name, makes an instance apply it a second time.
var migrations = []string{
	"000_keystore.up.sql",
	"000_schema.up.sql",
	"000_search.up.sql",
	"001_harness_enabled.up.sql",
}

// The merged set is exactly what the owners embed, flat and in order, and the
// merge does not panic. Two owners colliding on one base name panic here
// first: app.Migrations runs at every start and from every maintenance
// command.
func TestMigrations(t *testing.T) {
	t.Parallel()
	files, err := fs.Glob(app.Migrations(), "*.up.sql")
	assert.NoError(t, err)
	assert.Equal(t, migrations, files)
}

// Nothing but migrations reaches the merged set: mig would try to execute any
// other file it found there.
func TestMigrationsCarryNothingElse(t *testing.T) {
	t.Parallel()
	entries, err := fs.ReadDir(app.Migrations(), ".")
	assert.NoError(t, err)
	assert.Len(t, entries, len(migrations))
	for _, entry := range entries {
		assert.True(t, strings.HasSuffix(entry.Name(), ".up.sql"), entry.Name())
	}
}

// Every owner is represented, which catches a //go:embed that stopped
// matching: the merge is one filesystem, so a missing owner reads as a missing
// table and not as a missing file. ask is not merged: its tables live in the
// index database, which OpenAsk migrates from ask.Migrations.
func TestMigrationsCoverEveryOwner(t *testing.T) {
	t.Parallel()
	for _, name := range migrations {
		data, err := fs.ReadFile(app.Migrations(), name)
		assert.NoError(t, err, name)
		assert.Contains(t, string(data), "CREATE TABLE IF NOT EXISTS", name)
	}
}
