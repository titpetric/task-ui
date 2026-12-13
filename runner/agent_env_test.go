package runner

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestAgentEnv answers nothing for a manager without agents, and envLast takes the last value.
func TestAgentEnv(t *testing.T) {
	t.Parallel()
	m := &Manager{}
	assert.Len(t, m.agentEnv(context.Background(), []string{"TASK_UI_AGENT_USER=u1"}), 0)
	assert.Equal(t, "b", envLast([]string{"A=a", "A=b"}, "A"))
	assert.Equal(t, "", envLast([]string{"A=a"}, "B"))
}
