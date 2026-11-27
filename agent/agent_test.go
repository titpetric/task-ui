package agent

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A variable takes its last value, as a process reads the environment.
func TestAgent_getenv(t *testing.T) {
	t.Parallel()
	a := &Agent{Env: []string{"A=1", "A=2", "B=3"}}
	assert.Equal(t, "2", a.getenv("A"))
	assert.Equal(t, "3", a.getenv("B"))
	assert.Equal(t, "", a.getenv("C"))
	assert.Equal(t, "", a.getenv("=empty"))
}
