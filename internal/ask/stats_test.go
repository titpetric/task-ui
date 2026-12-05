package ask_test

import (
	"testing"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/assert"
)

// Stats reports what an index run read and wrote.
func TestStats(t *testing.T) {
	t.Parallel()
	stats := ask.Stats{Files: 3, Changed: 2, Removed: 1, Chunks: 7, Symbols: 5}
	assert.Equal(t, 3, stats.Files)
	assert.Equal(t, 5, stats.Symbols)
}
