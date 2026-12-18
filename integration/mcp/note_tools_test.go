package mcp_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/titpetric/task-ui/integration/mcp"
	"github.com/titpetric/task-ui/internal/assert"
)

// A prompt belongs to the dispatcher from a thread, so no MCP tool asks one.
func TestNoteTools_NoPrompt(t *testing.T) {
	t.Parallel()
	server := mcp.New(http.NotFoundHandler(), "")
	for _, tool := range server.Tools() {
		assert.NotEqual(t, "ask_prompt", tool.Name)
	}
}

// post_note writes the note as the token's user.
func TestPostNote(t *testing.T) {
	t.Parallel()
	server := mcp.New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/threads", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"n1","user_name":"ann","body":"hello","channel":"notes"}`))
	}), "")
	data, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "post_note", "arguments": map[string]any{"body": "hello"}}})
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(data)))
	assert.Contains(t, rec.Body.String(), "Left note n1 as ann.")
}
