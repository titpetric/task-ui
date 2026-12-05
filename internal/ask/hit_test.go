package ask_test

import (
	"testing"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/assert"
)

// A hit names the chunk, its line and the ingest time that backs it.
func TestHit(t *testing.T) {
	t.Parallel()
	hit := ask.Hit{Path: "deploy.md", Line: 3, Text: "Deploy", IngestedAt: "2026-12-05T10:00:00Z", Score: 0.5}
	assert.Equal(t, "deploy.md", hit.Path)
	assert.Equal(t, 3, hit.Line)
	assert.Equal(t, 0.5, hit.Score)
}
