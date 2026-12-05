package phpfront

import (
	"github.com/titpetric/phpscript/model"
)

// AskHit is a chunk of an ask index that matches a question, with the file, line and ingest time behind it.
type AskHit struct {
	Path       string
	Line       int
	Text       string
	IngestedAt string
	Score      float64
}

// askHits is the chunks of an ask answer as a PHP array, best first.
func askHits(hits []AskHit) *model.Array {
	out := model.NewArraySize(len(hits))
	for _, hit := range hits {
		out.Append(phpMap(
			"path", hit.Path,
			"line", int64(hit.Line),
			"text", hit.Text,
			"ingested_at", hit.IngestedAt,
			"score", hit.Score,
		))
	}
	return out
}
