package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
)

// The readiness check answers whatever watches the instance asks for.
func TestHealth(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	health(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "ok\n", w.Body.String())
}

// A sign out drops the cookie and sends the browser to the form.
func TestLogout(t *testing.T) {
	t.Parallel()
	a := &App{Guard: &access.Guard{}}
	w := httptest.NewRecorder()
	a.logout(w, httptest.NewRequest(http.MethodPost, "/logout", nil))

	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/login", w.Header().Get("Location"))
	cookies := w.Result().Cookies()
	assert.Equal(t, 1, len(cookies))
	if len(cookies) == 1 {
		assert.Equal(t, access.Cookie, cookies[0].Name)
	}
}
