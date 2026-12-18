//go:build integration

package storage_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/pdo/client"
	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// migrations is the schema of the instance, merged once for the binary: the
// owners are embedded trees and walking all four is work no test repeats.
//
// It comes from app and not from schema, because app is the one place that
// names the owners: see app/migrations.go.
var migrations = app.Migrations()

// newClient returns a pdo client over the shared pool, for the reads that
// scan straight into a model and the writes that name their columns.
func newClient(db storage.DB) *client.Client {
	return client.NewClient(db)
}

// newDB opens a private in-memory database with the schema applied.
func newDB(t *testing.T) storage.DB {
	t.Helper()
	db, err := storage.OpenAndMigrate(context.Background(), ":memory:", migrations)
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return db
}

// closedDB is a migrated database that is closed, so every query
// through it fails with "sql: database is closed".
//
// It is how the error paths of this package are tested. A method here
// is a query and a check of what the driver said; the check is most of
// the branches in the package and none of them can be reached by a
// well-formed call against a working database. A closed pool reaches
// every one of them at once, so a storage test comes in two halves: what
// the rows do, and what a dead pool does.
func closedDB(t *testing.T) storage.DB {
	t.Helper()
	db, err := storage.OpenAndMigrate(context.Background(), ":memory:", migrations)
	assert.NoError(t, err)
	assert.NoError(t, db.Close())
	return db
}

// errClosed is what the driver says once the pool is closed, and what
// every method is asserted to pass back unchanged: this package wraps no
// driver error, so the string arrives as the driver wrote it.
const errClosed = "sql: database is closed"

// brokenDB is a migrated database with tables dropped. A closed pool
// fails before a transaction opens, so it never reaches the statements
// inside one; a missing table opens the transaction and fails in it,
// which is the other half of the error paths.
func brokenDB(t *testing.T, tables ...string) storage.DB {
	t.Helper()
	db := newDB(t)
	drop(t, db, tables...)
	return db
}

// drop removes tables from a database that already holds rows, for the
// methods that need one before the table goes.
func drop(t *testing.T, db storage.DB, tables ...string) {
	t.Helper()
	for _, table := range tables {
		_, err := db.ExecContext(context.Background(), "DROP TABLE "+table)
		assert.NoError(t, err)
	}
}

// errNoTable is what the driver says for a statement against a table
// brokenDB dropped.
const errNoTable = "no such table"

// widenedDB is a migrated database with a column added to a table that
// the model type has no field for.
//
// It is the lever for the methods that write and then read the row back:
// a write names its columns and still succeeds, and the SELECT * that
// follows fails to scan. Nothing else reaches the second error of such a
// method, because the first one succeeding is what gets there.
func widenedDB(t *testing.T, table string) storage.DB {
	t.Helper()
	db := newDB(t)
	widen(t, db, table)
	return db
}

// widen adds the column to a table of a database that already holds
// rows, for the methods that need one to read back.
func widen(t *testing.T, db storage.DB, table string) {
	t.Helper()
	_, err := db.ExecContext(context.Background(), "ALTER TABLE "+table+" ADD COLUMN unexpected TEXT NOT NULL DEFAULT ''")
	assert.NoError(t, err)
}

// errNoField is what the pdo scanner says when a row holds a column the model type
// has no field for. widenedDB arranges that.
const errNoField = "missing destination name unexpected"

// refuse puts a trigger on a table that aborts every statement of one
// operation: INSERT, UPDATE or DELETE.
//
// It is the lever for the methods that read rows and then write them one
// at a time. The read has to succeed to reach the write, so nothing that
// breaks the table reaches it; a trigger leaves the read alone and fails
// the write the row after it.
func refuse(t *testing.T, db storage.DB, table, operation string) {
	t.Helper()
	_, err := db.ExecContext(context.Background(),
		"CREATE TRIGGER no_"+operation+" BEFORE "+operation+" ON "+table+
			" BEGIN SELECT RAISE(ABORT, 'refused'); END")
	assert.NoError(t, err)
}

// errRefused is what the trigger refuse installed says.
const errRefused = "refused"

func TestOpen(t *testing.T) {
	t.Parallel()
	db, err := storage.Open("")
	assert.NoError(t, err)
	var pool storage.DB = db
	assert.NoError(t, pool.Ping())
	assert.Equal(t, 1, db.Stats().MaxOpenConnections)
	db.Close()

	file, err := storage.Open("file:" + filepath.Join(t.TempDir(), "x.db"))
	assert.NoError(t, err)
	assert.NoError(t, file.Ping())
	file.Close()
}

func TestMigrate(t *testing.T) {
	t.Parallel()
	db, err := storage.Open(":memory:")
	assert.NoError(t, err)
	defer db.Close()
	ctx := context.Background()
	assert.NoError(t, storage.Migrate(ctx, db, migrations))
	assert.NoError(t, storage.Migrate(ctx, db, migrations), "applying twice is fine")

	// As many rows as there are migrations embedded, counted from the glob:
	// a migration added is a file added, and a number written here would
	// hold only until the next one. app's own test pins the names.
	files, err := fs.Glob(migrations, "*.up.sql")
	assert.NoError(t, err)

	var count int
	assert.NoError(t, newClient(db).Get(ctx, &count, "SELECT COUNT(*) FROM migrations WHERE project = ?", storage.Project))
	assert.Equal(t, len(files), count)
}

func TestOpenAndMigrate(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	var name string
	assert.NoError(t, newClient(db).Get(context.Background(), &name, "SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'run'"))
	assert.Equal(t, "run", name)

	_, err := storage.OpenAndMigrate(context.Background(), "file:/nonexistent/dir/x.db", migrations)
	assert.Error(t, err)
}

func TestErrNotFound(t *testing.T) {
	t.Parallel()
	assert.Error(t, storage.ErrNotFound)
	assert.Equal(t, "not found", storage.ErrNotFound.Error())
}

// Vacuum works on a live database.
func TestVacuum(t *testing.T) {
	t.Parallel()
	assert.NoError(t, storage.Vacuum(context.Background(), newDB(t)))
}

// TestMigrate_runParent holds the parent columns and their index on a
// freshly migrated database.
//
// The baseline creates them; a table rebuilt from a column list would drop one.
// named to sort before it adds a column the rebuild drops: the name
// run_with_parent is what keeps these two.
func TestMigrate_runParent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newDB(t)
	var columns []string
	assert.NoError(t, newClient(db).Select(ctx, &columns, "SELECT name FROM pragma_table_info('run') WHERE name LIKE 'parent%' ORDER BY name"))
	assert.Equal(t, []string{"parent_id", "parent_kind"}, columns)

	// The order carries the listing's, so neither query sorts.
	var index []string
	assert.NoError(t, newClient(db).Select(ctx, &index, "SELECT name FROM pragma_index_info('idx_run_parent')"))
	assert.Equal(t, []string{"parent_id", "started_at", "id"}, index)
}

// A database that cannot be migrated and a closed pool each return the
// error the driver gave them.
//
// Open itself has no error to test: sql.Open answers one only for a
// driver that is not registered, and the program links this one in.
func TestOpen_Errors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	notADatabase := filepath.Join(t.TempDir(), "text.db")
	assert.NoError(t, os.WriteFile(notADatabase, []byte(strings.Repeat("not a database", 100)), 0o600))
	_, err := storage.OpenAndMigrate(ctx, notADatabase, migrations)
	assert.Error(t, err, "a file that is not a database")

	assert.ErrorContains(t, storage.Migrate(ctx, closedDB(t), migrations), errClosed)
	assert.ErrorContains(t, storage.Vacuum(ctx, closedDB(t)), errClosed)
}
