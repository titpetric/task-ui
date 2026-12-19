package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/phpfront"
)

// The Instance page's backup list answers admins only, newest first.
func TestFrontHost_Backups(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	dir := filepath.Join(data, "backups")
	assert.NoError(t, os.MkdirAll(dir, 0o700))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "task-ui-20261219-100000.tgz"), []byte("old"), 0o600))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "task-ui-20261219-110000.tgz"), []byte("newer"), 0o600))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "other.tgz"), []byte("x"), 0o600))
	host := &FrontHost{Config: &phpfront.Instance{DataDir: data}}
	admin := access.WithUser(context.Background(), &model.User{Name: "root", Role: model.RoleAdmin})
	files := host.Backups(admin)
	assert.Equal(t, 2, len(files))
	assert.Equal(t, "task-ui-20261219-110000.tgz", files[0].Name)
	assert.Equal(t, int64(5), files[0].Size)

	viewer := access.WithUser(context.Background(), &model.User{Name: "ann", Role: model.RoleViewer})
	assert.Len(t, host.Backups(viewer), 0)
	assert.Len(t, host.Backups(context.Background()), 0)
}
