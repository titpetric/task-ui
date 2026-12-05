package phpfront

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A hit crosses as an array keyed by its path, line, text, ingest time and score, best first.
func TestAskHits(t *testing.T) {
	t.Parallel()
	out := askHits([]AskHit{
		{Path: "docs/deploy.md", Line: 3, Text: "Run atkins deploy.", IngestedAt: "2026-12-05T10:00:00Z", Score: 0.7},
	})
	assert.Equal(t, 1, out.Len())
	row := at(t, out, 0)
	path, _ := row.Get("path")
	line, _ := row.Get("line")
	text, _ := row.Get("text")
	ingested, _ := row.Get("ingested_at")
	score, _ := row.Get("score")
	assert.Equal(t, "docs/deploy.md", path)
	assert.Equal(t, int64(3), line)
	assert.Equal(t, "Run atkins deploy.", text)
	assert.Equal(t, "2026-12-05T10:00:00Z", ingested)
	assert.Equal(t, 0.7, score)
	assert.Equal(t, 0, askHits(nil).Len())
}
