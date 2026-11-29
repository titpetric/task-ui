package access_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/assert"
)

// Attach keeps nobody out: a request with no session reaches /login with no user on it.
// Require would redirect that same request to /login.
func TestGuardAttachKeepsNobodyOut(t *testing.T) {
	t.Parallel()
	guard := &access.Guard{LoginPath: "/login"}
	var drawn bool
	var reader *model.User
	page := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		drawn = true
		reader = access.UserFrom(r.Context())
	})

	w := httptest.NewRecorder()
	guard.Attach(page).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/login", nil))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, drawn)
	assert.Nil(t, reader)
}

// NewGuard reads the users from the sessions and sends a browser to /login.
func TestNewGuard(t *testing.T) {
	t.Parallel()
	guard := access.NewGuard(access.NewSessions(nil, nil, access.SessionPolicy{}))
	assert.Equal(t, "/login", guard.LoginPath)
}

// A request with neither a token nor a session signs in nobody.
func TestGuard_User(t *testing.T) {
	t.Parallel()
	guard := access.NewGuard(access.NewSessions(nil, nil, access.SessionPolicy{}))
	assert.Nil(t, guard.User(httptest.NewRequest(http.MethodGet, "/runs", nil)))
}

// Require sends a browser without a session back to the page it asked for.
func TestGuard_Require(t *testing.T) {
	t.Parallel()
	guard := access.NewGuard(access.NewSessions(nil, nil, access.SessionPolicy{}))
	w := httptest.NewRecorder()
	guard.Require(http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/runs", nil))

	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/login?back=%2Fruns", w.Header().Get("Location"))
}

func TestIsHTTPS(t *testing.T) {
	t.Parallel()
	assert.True(t, access.IsHTTPS(httptest.NewRequest(http.MethodGet, "https://x/", nil)))
	assert.False(t, access.IsHTTPS(httptest.NewRequest(http.MethodGet, "http://x/", nil)))
	r := httptest.NewRequest(http.MethodGet, "http://x/", nil)
	r.Header.Set("X-Forwarded-Proto", "HTTPS")
	assert.True(t, access.IsHTTPS(r))
}

// A run token signs in the MCP server and the agent model proxy alone: the
// paths the guard reads are the ones the composition mounts them at, and
// nothing beside them.
func TestRunTokenPath(t *testing.T) {
	t.Parallel()
	assert.True(t, access.RunTokenPath("/api/mcp"))
	assert.True(t, access.RunTokenPath("/api/mcp/"))
	assert.True(t, access.RunTokenPath("/api/agent/openai/v1/models"))
	assert.True(t, access.RunTokenPath("/api/agent/anthropic/v1/messages"))
	assert.Equal(t, access.MCPPath, "/api/mcp")
	assert.Equal(t, access.AgentPath, "/api/agent")
	assert.False(t, access.RunTokenPath("/api/artifacts"))
	assert.False(t, access.RunTokenPath("/api"))
	assert.False(t, access.RunTokenPath("/api/mcp-tool"))
	assert.False(t, access.RunTokenPath("/api/agentx"))
	assert.False(t, access.RunTokenPath("/artifacts"))
	assert.False(t, access.RunTokenPath("/"))
}

// A live run token on a route that is not the MCP server signs in nobody, so
// Require answers the API with 401 rather than the user's own permissions.
func TestGuard_RunTokenSignsInMCPAlone(t *testing.T) {
	t.Parallel()
	tokens := access.NewRunTokens()
	token, revoke, err := tokens.Issue("user-1", "thread-1")
	assert.NoError(t, err)
	defer revoke()

	guard := &access.Guard{RunTokens: tokens, LoginPath: "/login"}
	req := httptest.NewRequest(http.MethodGet, "/api/artifacts", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	assert.Nil(t, guard.User(req), "a run token signs in no route but the MCP server")

	w := httptest.NewRecorder()
	guard.Require(http.NotFoundHandler()).ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
