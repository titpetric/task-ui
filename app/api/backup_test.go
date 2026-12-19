package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
)

// backupRoutes builds the handlers over a temporary data directory.
func backupRoutes(t *testing.T) (http.Handler, string) {
	t.Helper()
	data := t.TempDir()
	dir := filepath.Join(data, "backups")
	assert.NoError(t, os.MkdirAll(dir, 0o700))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "task-ui-20261219-100000.tgz"), []byte("archive"), 0o600))
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("other"), 0o600))
	return api.New(api.Options{Data: data}).Routes(), data
}

// Backups list and download for admins; readers without admin are refused.
func TestHandlers_Backups(t *testing.T) {
	t.Parallel()
	handler, _ := backupRoutes(t)

	admin := httptest.NewRequest(http.MethodGet, "/backups", nil)
	admin = admin.WithContext(access.WithUser(admin.Context(), &model.User{Name: "root", Role: model.RoleAdmin}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, admin)
	assert.Equal(t, http.StatusOK, rec.Code)
	var body struct {
		Backups []struct {
			Name string `json:"name"`
			Size int64  `json:"size"`
		} `json:"backups"`
	}
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 1, len(body.Backups))
	assert.Equal(t, "task-ui-20261219-100000.tgz", body.Backups[0].Name)
	assert.Equal(t, int64(7), body.Backups[0].Size)

	req := httptest.NewRequest(http.MethodGet, "/backups/task-ui-20261219-100000.tgz", nil)
	req = req.WithContext(access.WithUser(req.Context(), &model.User{Name: "root", Role: model.RoleAdmin}))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "archive", rec.Body.String())
	assert.Contains(t, rec.Header().Get("Content-Disposition"), "task-ui-20261219-100000.tgz")

	viewer := httptest.NewRequest(http.MethodGet, "/backups", nil)
	viewer = viewer.WithContext(access.WithUser(viewer.Context(), &model.User{Name: "ann", Role: model.RoleViewer}))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, viewer)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	bad := httptest.NewRequest(http.MethodGet, "/backups/..%2Ftask-ui-x.tgz", nil)
	bad = bad.WithContext(access.WithUser(bad.Context(), &model.User{Name: "root", Role: model.RoleAdmin}))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, bad)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
