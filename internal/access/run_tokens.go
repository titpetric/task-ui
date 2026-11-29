package access

import (
	"context"
	"sync"
)

// RunTokens are the tokens task-ui mints for a Claude run it starts: a run
// reaches task-ui's MCP server as the user who started it. One is minted
// when the run starts and revoked when it ends, held in memory alone, never
// listed among the user's tokens and never shown.
//
// A run token signs in with its user's own permissions, MCP access or not,
// and it signs in two paths: the MCP server at MCPPath and the agent model
// proxy at AgentPath. It names the thread the run answers, where what the
// run starts reports.
type RunTokens struct {
	mu     sync.Mutex
	tokens map[string]runToken // token hash -> its run
}

// runToken is the run a token signs in: its user and its thread.
type runToken struct {
	user, thread string
}

// NewRunTokens returns an empty set of run tokens.
func NewRunTokens() *RunTokens {
	return &RunTokens{tokens: map[string]runToken{}}
}

// Issue mints a token for the user of a run that answers the thread, a
// note's ID, and returns it with the revoke that ends it.
func (t *RunTokens) Issue(userID, thread string) (string, func(), error) {
	token, hash, err := NewToken()
	if err != nil {
		return "", nil, err
	}
	t.mu.Lock()
	t.tokens[hash] = runToken{user: userID, thread: thread}
	t.mu.Unlock()
	revoke := func() {
		t.mu.Lock()
		delete(t.tokens, hash)
		t.mu.Unlock()
	}
	return token, revoke, nil
}

// User returns the user ID of a live run token, false for a token that is not live.
func (t *RunTokens) User(token string) (string, bool) {
	run, ok := t.run(token)
	return run.user, ok
}

// Thread returns the ID of the note a live run token's run answers.
func (t *RunTokens) Thread(token string) string {
	run, _ := t.run(token)
	return run.thread
}

func (t *RunTokens) run(token string) (runToken, bool) {
	if t == nil {
		return runToken{}, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	run, ok := t.tokens[HashToken(token)]
	return run, ok
}

type runKey struct{}

// FromRun reports whether a run token signed the request in. A run token needs no MCP flag on the user.
func FromRun(ctx context.Context) bool {
	_, ok := ctx.Value(runKey{}).(runToken)
	return ok
}

// RunThread returns the ID of the note the request's run answers, empty for a request of no run.
func RunThread(ctx context.Context) string {
	run, _ := ctx.Value(runKey{}).(runToken)
	return run.thread
}

// withRun marks a context as a run token's.
func withRun(ctx context.Context, run runToken) context.Context {
	return context.WithValue(ctx, runKey{}, run)
}
