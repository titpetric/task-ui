package app

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// An instance with no live sessions answers no processes, and a missing board
// is the same.
func TestFrontHost_Processes(t *testing.T) {
	t.Parallel()
	var none *FrontHost
	assert.Equal(t, 0, len(none.Processes(context.Background())))
	assert.Equal(t, 0, len((&FrontHost{}).Processes(context.Background())))
}
