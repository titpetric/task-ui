//go:build integration

package app_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/storage"
)

// TestNew builds a whole instance over a temporary data directory and asks it
// for the three paths that answer at the root.
//
// Nothing else builds one: wire mounts the front end, the byte streams, the
// API and the assets on one router, and chi panics on a second Mount of one
// pattern. A unit test over a handler proves nothing about that.
// A legacy internal workspace row is deleted at start: the root is not a workspace.
func TestNewPurgesInternalWorkspace(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "workspaces")
	assert.NoError(t, os.MkdirAll(root, 0o755))
	t.Setenv("TASK_UI_DATA", filepath.Join(base, "data"))
	t.Setenv("TASK_UI_SSH_DIR", filepath.Join(base, "keys"))
	t.Setenv("TASK_UI_WORKSPACE", root)
	t.Setenv("TASK_UI_DISCOVER", "false")

	cfg, err := app.NewConfigAt(base, nil)
	assert.NoError(t, err)
	assert.NoError(t, os.MkdirAll(cfg.DataDir, 0o755))
	db, err := storage.OpenAndMigrate(context.Background(), cfg.DB, app.Migrations())
	assert.NoError(t, err)
	if db == nil {
		return
	}
	_, err = db.ExecContext(context.Background(), "INSERT INTO workspace (id, folder, title) VALUES ('legacy', 'internal', 'Internal')")
	assert.NoError(t, err)
	assert.NoError(t, db.Close())

	instance, err := app.New(context.Background(), cfg, "test")
	assert.NoError(t, err)
	if instance == nil {
		return
	}
	defer instance.Close()

	_, err = instance.Storage.Workspaces.GetByFolder(context.Background(), "internal")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

func TestNew(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "workspaces")
	assert.NoError(t, os.MkdirAll(root, 0o755))
	t.Setenv("TASK_UI_DATA", filepath.Join(base, "data"))
	t.Setenv("TASK_UI_SSH_DIR", filepath.Join(base, "keys"))
	t.Setenv("TASK_UI_WORKSPACE", root)
	t.Setenv("TASK_UI_DISCOVER", "false")

	cfg, err := app.NewConfigAt(base, nil)
	assert.NoError(t, err)

	instance, err := app.New(context.Background(), cfg, "test")
	assert.NoError(t, err)
	if instance == nil {
		return
	}
	defer instance.Close()

	server := httptest.NewServer(instance.Handler())
	defer server.Close()

	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	tests := []struct {
		path string
		want int
	}{
		{path: "/healthz", want: http.StatusOK},
		{path: "/login", want: http.StatusOK},
		{path: "/", want: http.StatusSeeOther},
	}
	for _, test := range tests {
		answer, err := client.Get(server.URL + test.path)
		assert.NoError(t, err)
		if err != nil {
			continue
		}
		assert.Equal(t, test.want, answer.StatusCode, test.path)
		answer.Body.Close()
	}
}

// A new instance signs in as admin/admin, the setup form replaces it, and the default user signs in no more.
func TestSetupThroughHTTP(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "workspaces")
	assert.NoError(t, os.MkdirAll(root, 0o755))
	t.Setenv("TASK_UI_DATA", filepath.Join(base, "data"))
	t.Setenv("TASK_UI_SSH_DIR", filepath.Join(base, "keys"))
	t.Setenv("TASK_UI_WORKSPACE", root)
	t.Setenv("TASK_UI_DISCOVER", "false")

	cfg, err := app.NewConfigAt(base, nil)
	assert.NoError(t, err)
	instance, err := app.New(context.Background(), cfg, "test")
	assert.NoError(t, err)
	if instance == nil {
		return
	}
	defer instance.Close()

	server := httptest.NewServer(instance.Handler())
	defer server.Close()

	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	post := func(path string, form url.Values, cookie *http.Cookie) *http.Response {
		t.Helper()
		request, err := http.NewRequest(http.MethodPost, server.URL+path, strings.NewReader(form.Encode()))
		assert.NoError(t, err)
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("Origin", server.URL)
		if cookie != nil {
			request.AddCookie(cookie)
		}
		answer, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		answer.Body.Close()
		return answer
	}
	session := func(answer *http.Response) *http.Cookie {
		t.Helper()
		for _, cookie := range answer.Cookies() {
			if cookie.Name == access.Cookie {
				return cookie
			}
		}
		return nil
	}

	answer := post("/login", url.Values{"username": {"admin"}, "password": {"admin"}, "back": {"/"}}, nil)
	assert.Equal(t, http.StatusSeeOther, answer.StatusCode)
	assert.Equal(t, "/setup", answer.Header.Get("Location"))
	first := session(answer)
	assert.NotNil(t, first)

	request, err := http.NewRequest(http.MethodGet, server.URL+"/setup", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.AddCookie(first)
	page, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(page.Body)
	page.Body.Close()
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, page.StatusCode)
	assert.Contains(t, string(body), "Set up task-ui")

	answer = post("/setup", url.Values{"username": {"miguel"}, "password": {"secret-password"}, "confirm": {"secret-password"}}, first)
	assert.Equal(t, http.StatusSeeOther, answer.StatusCode)
	assert.Equal(t, "/", answer.Header.Get("Location"))
	second := session(answer)
	assert.NotNil(t, second)

	request, err = http.NewRequest(http.MethodGet, server.URL+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.AddCookie(second)
	home, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	home.Body.Close()
	assert.Equal(t, http.StatusOK, home.StatusCode)

	// The root's pages carry no prefix, and the paths the root had are gone:
	// a page that moved answers 404 and no redirect stands in for it.
	for _, test := range []struct {
		path string
		want int
	}{
		{path: "/threads", want: http.StatusOK},
		{path: "/inventory", want: http.StatusOK},
		{path: "/workflows", want: http.StatusOK},
		{path: "/artifacts", want: http.StatusOK},
		{path: "/schedules", want: http.StatusOK},
		{path: "/f", want: http.StatusOK},
		{path: "/w/internal/threads", want: http.StatusNotFound},
		{path: "/f/internal", want: http.StatusNotFound},
	} {
		request, err = http.NewRequest(http.MethodGet, server.URL+test.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		request.AddCookie(second)
		page, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		page.Body.Close()
		assert.Equal(t, test.want, page.StatusCode, test.path)
	}

	// The workspaces page lists workspaces alone: a project belongs to one.
	request, err = http.NewRequest(http.MethodGet, server.URL+"/settings/workspaces", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.AddCookie(second)
	page, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	body, err = io.ReadAll(page.Body)
	page.Body.Close()
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, page.StatusCode)
	assert.Contains(t, string(body), "Add workspace")
	assert.NotContains(t, string(body), "Root projects")

	answer = post("/login", url.Values{"username": {"admin"}, "password": {"admin"}, "back": {"/"}}, nil)
	assert.Equal(t, http.StatusSeeOther, answer.StatusCode)
	assert.Contains(t, answer.Header.Get("Location"), "/login?error=credentials")
}
