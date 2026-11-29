package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/runner"
)

// A path outside threads/ is open to a reader with artifact/view; one inside needs the thread's reader.
func TestHandlers_threadPathAllowed(t *testing.T) {
	t.Parallel()
	h := &Handlers{}
	r := httptest.NewRequest("GET", "/api/artifacts/tree", nil)
	assert.True(t, h.threadPathAllowed(r, "tools/build.sh"))
	assert.True(t, h.threadPathAllowed(r, "coverage/index.html"))
	assert.True(t, h.threadPathAllowed(r, "threads"), "the root lists the thread folders it may show")
	assert.False(t, h.threadPathAllowed(r, "threads/th1/report.md"))
	assert.False(t, h.threadPathAllowed(r, "run1/threads/th1/report.md"))
}

// Emptying the tree is a POST whose body carries the phrase, word for word:
// a missing or an approximate one is refused, and the collection itself takes
// no DELETE to empty. TestEmptyArtifactsThroughHTTP proves the refusal leaves
// a file of the tree where it was, this one the statuses alone.
func TestHandlers_emptyArtifacts(t *testing.T) {
	t.Parallel()
	h := &Handlers{opts: Options{Runner: runner.New(runner.Options{})}}
	admin := &model.User{Name: "root", Role: model.RoleAdmin}

	call := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		var req *http.Request
		if body == "" {
			req = httptest.NewRequest(method, target, nil)
		} else {
			req = httptest.NewRequest(method, target, strings.NewReader(body))
		}
		req = req.WithContext(access.WithUser(req.Context(), admin))
		w := httptest.NewRecorder()
		h.Routes().ServeHTTP(w, req)
		return w
	}

	assert.Equal(t, http.StatusBadRequest, call(http.MethodPost, "/artifacts/empty", "").Code, "no body")
	assert.Equal(t, http.StatusBadRequest, call(http.MethodPost, "/artifacts/empty", `{"confirm":"delete"}`).Code, "the wrong phrase")
	assert.Equal(t, http.StatusBadRequest, call(http.MethodPost, "/artifacts/empty", `{}`).Code, "no phrase")
	assert.Equal(t, http.StatusMethodNotAllowed, call(http.MethodDelete, "/artifacts", "").Code, "the collection takes no DELETE")
	assert.Equal(t, http.StatusNoContent, call(http.MethodPost, "/artifacts/empty", `{"confirm":"`+emptyPhrase+`"}`).Code, "the phrase")
}
