package note

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestBoardAgentEnv answers nothing for a board without users or a name.
func TestBoardAgentEnv(t *testing.T) {
	t.Parallel()
	b := &Board{}
	assert.Len(t, b.agentEnv(context.Background(), "claude"), 0)
	assert.Len(t, b.agentEnv(context.Background(), ""), 0)
}
