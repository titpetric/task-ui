//go:build integration

package agent

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// An unknown or missing command fails with the usage line, listing live among the commands.
func TestAgent_Run(t *testing.T) {
	t.Parallel()
	err := (&Agent{}).Run(t.Context(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "note|prompt|shell|live")
	assert.Error(t, (&Agent{}).Run(t.Context(), []string{"nope"}))
}
