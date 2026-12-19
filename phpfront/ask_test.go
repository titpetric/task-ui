package phpfront

import (
	"errors"
	"testing"

	"github.com/titpetric/phpscript/model"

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

// An ask answer crosses with its generated text, error and full document sources.
func TestAskAnswer(t *testing.T) {
	t.Parallel()
	out := askAnswer(AskAnswer{
		Answer: "Ship it [1].",
		Error:  "",
		Sources: []AskSource{
			{Workspace: "malta", Project: "site", Path: "malta/site/README.md", Line: 1, End: 4, Text: "# Site\n\nShip it.\n", IngestedAt: "2026-12-05T10:00:00Z", Score: 0.7},
		},
	})
	answer, _ := out.Get("answer")
	said, _ := out.Get("error")
	sources, _ := out.Get("sources")
	assert.Equal(t, "Ship it [1].", answer)
	assert.Equal(t, "", said)
	rows, ok := sources.(*model.Array)
	assert.True(t, ok)
	assert.Equal(t, 1, rows.Len())
}

// A build crosses as its counts and the error a page prints, empty when it worked.
func TestAskStats(t *testing.T) {
	t.Parallel()
	out := askStats(AskStats{Files: 3, Changed: 1, Removed: 2, Chunks: 9, Symbols: 4}, nil)
	files, _ := out.Get("files")
	chunks, _ := out.Get("chunks")
	said, _ := out.Get("error")
	assert.Equal(t, int64(3), files)
	assert.Equal(t, int64(9), chunks)
	assert.Equal(t, "", said)

	out = askStats(AskStats{}, errors.New("a refused path"))
	said, _ = out.Get("error")
	assert.Equal(t, "a refused path", said)
}
