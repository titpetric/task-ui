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

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
)

// Emptying the tree over the router takes a POST of its own route and the
// phrase in the body; a DELETE of the collection answers the method, not the
// delete, and a body without the words removes nothing.
func TestEmptyArtifactsThroughHTTP(t *testing.T) {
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

	signIn := func() *http.Cookie {
		t.Helper()
		form := url.Values{"username": {"admin"}, "password": {"admin"}, "back": {"/"}}
		request, err := http.NewRequest(http.MethodPost, server.URL+"/login", strings.NewReader(form.Encode()))
		assert.NoError(t, err)
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("Origin", server.URL)
		answer, err := client.Do(request)
		assert.NoError(t, err)
		answer.Body.Close()
		for _, cookie := range answer.Cookies() {
			if cookie.Name == access.Cookie {
				return cookie
			}
		}
		t.Fatal("no session cookie")
		return nil
	}

	// The setup page replaces admin/admin, and the session it hands back is
	// the one the pages and the API answer.
	session := signIn()
	form := url.Values{"username": {"root"}, "password": {"secret-password"}, "confirm": {"secret-password"}}
	request, err := http.NewRequest(http.MethodPost, server.URL+"/setup", strings.NewReader(form.Encode()))
	assert.NoError(t, err)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Origin", server.URL)
	request.AddCookie(session)
	setup, err := client.Do(request)
	assert.NoError(t, err)
	setup.Body.Close()
	assert.Equal(t, http.StatusSeeOther, setup.StatusCode)
	for _, cookie := range setup.Cookies() {
		if cookie.Name == access.Cookie {
			session = cookie
		}
	}
	call := func(method, path, body string) int {
		t.Helper()
		request, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		assert.NoError(t, err)
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		request.Header.Set("Origin", server.URL)
		request.AddCookie(session)
		answer, err := client.Do(request)
		assert.NoError(t, err)
		answer.Body.Close()
		return answer.StatusCode
	}

	// The page draws the window that asks for the words: the shell's dialog
	// carries the field the script fills, and the Delete all action names the
	// route and the phrase.
	request, err = http.NewRequest(http.MethodGet, server.URL+"/artifacts", nil)
	assert.NoError(t, err)
	request.AddCookie(session)
	page, err := client.Do(request)
	assert.NoError(t, err)
	body, err := io.ReadAll(page.Body)
	page.Body.Close()
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, page.StatusCode)
	assert.Contains(t, string(body), `id="confirm-phrase"`, "the dialog asks for a phrase")
	assert.Contains(t, string(body), "/api/artifacts/empty", "the action names the route")
	assert.Contains(t, string(body), "data-empty-tree", "the action is the whole tree")
	assert.Contains(t, string(body), "data-confirm-phrase", "and the words")

	assert.Equal(t, http.StatusOK, call(http.MethodGet, "/api/artifacts", ""))
	assert.Equal(t, http.StatusMethodNotAllowed, call(http.MethodDelete, "/api/artifacts", ""), "the collection takes no DELETE")
	assert.Equal(t, http.StatusBadRequest, call(http.MethodPost, "/api/artifacts/empty", ""), "no body")
	assert.Equal(t, http.StatusBadRequest, call(http.MethodPost, "/api/artifacts/empty", `{"confirm":"yes"}`), "the wrong phrase")
	assert.Equal(t, http.StatusNoContent, call(http.MethodPost, "/api/artifacts/empty", `{"confirm":"delete all artifacts"}`), "the phrase")
}
