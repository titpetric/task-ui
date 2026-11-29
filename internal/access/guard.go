package access

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/storage"
)

// Cookie is the name of the session cookie.
const Cookie = "task_ui_session"

// APIPath is where the JSON API answers; MCPPath is the MCP server and
// AgentPath the model proxy beside it. A run token and a legacy MCP token
// sign in those two mounts alone. The composition mounts both from these, so
// the guard, the mounts and the run's own environment cannot drift apart.
const (
	APIPath   = "/api"
	MCPPath   = APIPath + "/mcp"
	AgentPath = APIPath + "/agent"
)

// RunTokenPath reports whether a run token, like a legacy MCP token, may
// sign in a request to path: the MCP server and the agent model proxy alone.
// The run's own secret is read through RunSecret, which takes the token
// itself, so a run token on any other path of the API signs in nobody. A
// front end or a second mount that read the path differently cannot widen it.
func RunTokenPath(path string) bool {
	return underPath(path, MCPPath) || underPath(path, AgentPath)
}

// underPath reports whether path is prefix or a path below it.
func underPath(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// Guard resolves the user of a request and keeps the ones without one
// out. Login is the only way in. A bearer token decides alone: one that
// signs in nobody leaves the request without a user, and the request's
// cookie goes unread.
type Guard struct {
	Sessions *Sessions
	Users    *storage.UserStorage
	// Tokens sign clients in without a session, through an
	// Authorization: Bearer header. Nil turns them off.
	Tokens *storage.UserAuthTokenStorage
	// RunTokens sign in the Claude runs task-ui starts, for as long as
	// each runs. Nil turns them off.
	RunTokens *RunTokens
	// LoginPath is where the guard sends a browser without a session.
	LoginPath string
	// Now is the clock a token's expiry reads; nil is the real time.
	Now func() time.Time
}

// NewGuard returns a guard over sessions, reading users from sessions.Users and redirecting to /login.
func NewGuard(sessions *Sessions) *Guard {
	return &Guard{Sessions: sessions, Users: sessions.Users, LoginPath: "/login"}
}

// User resolves the user of a request from a bearer token or the session cookie, nil for nobody.
func (g *Guard) User(r *http.Request) *model.User {
	user, _, _ := g.resolve(nil, r)
	return user
}

// resolve is User, with the signing token's ID, and renews the cookie on a writer.
func (g *Guard) resolve(w http.ResponseWriter, r *http.Request) (*model.User, string, error) {
	if token := BearerToken(r); token != "" {
		user, id, kind, err := g.bearer(r.Context(), r.URL.Path, token)
		// A run or legacy MCP token signs in /api/mcp and the agent model
		// proxy alone: the session of an agent reaches no page of task-ui
		// nor an API route a page calls.
		if kind == model.TokenMCP && !RunTokenPath(r.URL.Path) {
			return nil, "", ErrMCPOnly
		}
		return user, id, err
	}
	cookie, err := r.Cookie(Cookie)
	if err != nil {
		return nil, "", nil
	}
	user, until, err := g.Sessions.Resolve(r.Context(), cookie.Value)
	if err != nil {
		return nil, "", nil
	}
	if w != nil && !until.IsZero() {
		g.renew(w, r, cookie.Value, until)
	}
	return user, "", nil
}

// renew writes the cookie of a session whose expiry moved.
func (g *Guard) renew(w http.ResponseWriter, r *http.Request, token string, until time.Time) {
	seconds := int(until.Sub(g.now()).Seconds())
	if seconds <= 0 {
		return
	}
	http.SetCookie(w, cookie(r, token, seconds))
}

// cookie returns the session cookie. A sign in, a renewal and a sign out all take its scope from here.
func cookie(r *http.Request, token string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     Cookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   IsHTTPS(r),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   maxAge,
	}
}

// bearer resolves the user of a token, its kind, and records its use. A run
// token signs in the MCP server and the agent model proxy alone; on any other
// path it is no token, and the request carries no user.
func (g *Guard) bearer(ctx context.Context, path, token string) (*model.User, string, string, error) {
	if id, ok := g.RunTokens.User(token); ok {
		if !RunTokenPath(path) {
			return nil, "", "", nil
		}
		user, err := g.Users.Get(ctx, id)
		if err != nil {
			return nil, "", "", nil
		}
		return user, "", "", nil
	}
	if g.Tokens == nil {
		return nil, "", "", nil
	}
	row, err := g.Tokens.Find(ctx, HashToken(token))
	if err != nil {
		return nil, "", "", nil
	}
	if row.ExpiresAt != nil && !g.now().Before(*row.ExpiresAt) {
		return nil, "", "", ErrTokenExpired
	}
	user, err := g.Users.Get(ctx, row.UserID)
	if err != nil {
		return nil, "", "", nil
	}
	_ = g.Tokens.Touch(ctx, row.ID)
	return user, row.ID, row.Kind, nil
}

func (g *Guard) now() time.Time {
	if g.Now != nil {
		return g.Now()
	}
	return time.Now()
}

func (g *Guard) lookup(ctx context.Context, name string) *model.User {
	user, err := g.Users.GetByName(ctx, name)
	if err != nil {
		return nil
	}
	return user
}

// Require sends visitors without a session to the login screen and answers API and websocket requests with 401.
func (g *Guard) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, token, err := g.resolve(w, r)
		if user == nil {
			if errors.Is(err, ErrTokenExpired) {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}
			if errors.Is(err, ErrMCPOnly) {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}
			if g.wantsPage(r) {
				http.Redirect(w, r, g.LoginPath+"?back="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
				return
			}
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, g.with(r, user, token))
	})
}

// Attach names the user of a request and keeps nobody out: the handler reads the user of a session, and nil where there is none.
// The sign in page needs the name without the check: it sends a signed in reader home and never draws the form for one.
// Require cannot tell it that: a reader with no session would be redirected from /login to /login.
func (g *Guard) Attach(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, token, _ := g.resolve(w, r)
		if user == nil {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, g.with(r, user, token))
	})
}

// with is the request as the handler behind the guard reads it.
func (g *Guard) with(r *http.Request, user *model.User, token string) *http.Request {
	ctx := WithUser(r.Context(), user)
	if token != "" {
		ctx = WithToken(ctx, token)
	}
	if run, ok := g.RunTokens.run(BearerToken(r)); ok {
		ctx = withRun(ctx, run)
	}
	return r.WithContext(ctx)
}

// wantsPage reports a browser's request for a page, which gets a redirect.
func (g *Guard) wantsPage(r *http.Request) bool {
	return r.Method == http.MethodGet &&
		!strings.HasPrefix(r.URL.Path, "/api/") && !strings.HasPrefix(r.URL.Path, "/ws/")
}

// SetCookie opens a session for a user and issues its cookie.
func (g *Guard) SetCookie(w http.ResponseWriter, r *http.Request, user *model.User) error {
	token, err := g.Sessions.Issue(r.Context(), user)
	if err != nil {
		return err
	}
	http.SetCookie(w, cookie(r, token, int(g.Sessions.Policy().TTL.Seconds())))
	return nil
}

// ClearCookie deletes the session of a request, so its old cookie signs in nobody, and clears the cookie.
func (g *Guard) ClearCookie(w http.ResponseWriter, r *http.Request) error {
	var err error
	if cookie, cerr := r.Cookie(Cookie); cerr == nil {
		err = g.Sessions.Revoke(r.Context(), cookie.Value)
	}
	http.SetCookie(w, cookie(r, "", -1))
	return err
}

// IsHTTPS reports whether the request came over TLS, directly or through a proxy that says so.
func IsHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}
