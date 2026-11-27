package api

import (
	"net/http/httptest"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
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
