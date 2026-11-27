//go:build integration

package app_test

import (
	"context"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// A cleaner reads the database and the data directory it prunes.
func TestNewCleaner(t *testing.T) {
	t.Parallel()
	db, err := storage.OpenAndMigrate(context.Background(), ":memory:", app.Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	cleaner := app.NewCleaner(db, &app.Config{DataDir: t.TempDir(), Root: t.TempDir()}, "")
	assert.NotNil(t, cleaner)
	assert.Equal(t, db, cleaner.DB)
}
