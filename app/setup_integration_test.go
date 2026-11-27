//go:build integration

package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// newSetup returns an instance with the default admin seeded and the setup pending.
func newSetup(t *testing.T) *App {
	t.Helper()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", Migrations())
	assert.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	data := t.TempDir()
	a := &App{Config: &Config{DataDir: data, Htpasswd: filepath.Join(data, ".htpasswd")}, Storage: NewAppStorage(db)}
	a.UsersFile = NewUsersFile(a.Config.Htpasswd)
	assert.NoError(t, a.seedAdmin(ctx))
	_, _, err = a.UsersFile.Sync(ctx, a.Storage.Users, a.Storage.Passwords)
	assert.NoError(t, err)
	assert.NoError(t, a.settleSetup(ctx))
	a.Guard = access.NewGuard(access.NewSessions(a.Storage.Sessions, a.Storage.Users, access.SessionPolicy{TTL: time.Hour}))
	return a
}

// The form replaces the default admin with an admin of the reader's making, and signs the reader in as them.
func TestSetup(t *testing.T) {
	ctx := context.Background()
	a := newSetup(t)
	assert.True(t, a.setupPending())

	form := url.Values{"username": {"miguel"}, "password": {"secret-password"}, "confirm": {"secret-password"}}
	r := httptest.NewRequest(http.MethodPost, "/setup", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	a.setup(w, r)

	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/", w.Header().Get("Location"))
	assert.False(t, a.setupPending())
	_, err := os.Stat(a.setupPath())
	assert.True(t, os.IsNotExist(err), "the marker is gone")

	user, err := a.Storage.Users.GetByName(ctx, "miguel")
	assert.NoError(t, err)
	assert.True(t, user.Admin)
	assert.Equal(t, model.RoleRunner, user.Role)

	_, err = a.Storage.Users.GetByName(ctx, "admin")
	assert.ErrorIs(t, err, storage.ErrNotFound)

	creds, err := access.LoadHtpasswd(a.Config.Htpasswd)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(creds))
	assert.Equal(t, "miguel", creds[0].Name)

	cookies := w.Result().Cookies()
	assert.Equal(t, 1, len(cookies))
	if len(cookies) == 1 {
		r = httptest.NewRequest(http.MethodGet, "/", nil)
		r.AddCookie(cookies[0])
		assert.Equal(t, user.ID, a.Guard.User(r).ID)
	}
}

// A mismatched confirmation leaves the default admin and the marker in place.
func TestSetupRefusesConfirm(t *testing.T) {
	a := newSetup(t)
	form := url.Values{"username": {"miguel"}, "password": {"secret-password"}, "confirm": {"other-password"}}
	r := httptest.NewRequest(http.MethodPost, "/setup", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	a.setup(w, r)

	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/setup?error=confirm", w.Header().Get("Location"))
	assert.True(t, a.setupPending())
	_, err := a.Storage.Users.GetByName(context.Background(), "admin")
	assert.NoError(t, err)
}

// Every page of a pending instance answers with the setup page, except the setup form itself.
func TestSetupRedirect(t *testing.T) {
	a := &App{}
	a.setupOn.Store(true)
	w := httptest.NewRecorder()
	a.setupRedirect(http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/runs", nil))

	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/setup", w.Header().Get("Location"))

	w = httptest.NewRecorder()
	a.setupRedirect(http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/setup", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)
}
