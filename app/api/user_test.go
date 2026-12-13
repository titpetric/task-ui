package api

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestUserRequest reports a request that changes any flag, the default agent included.
func TestUserRequest(t *testing.T) {
	t.Parallel()
	assert.False(t, (&UserRequest{}).flags())
	assert.True(t, (&UserRequest{DefaultAgent: boolp(true)}).flags())
	assert.True(t, (&UserRequest{Role: "runner"}).flags())
}
