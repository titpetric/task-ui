package ask

import (
	"sort"

	"github.com/titpetric/task-ui/storage"
)

// minScore is the similarity under which a chunk does not support an answer.
const minScore = 0.05

// Rank returns the limit best chunks of rows for query, a chunk under minScore left out.
func Rank(query string, rows []storage.AskChunkRow, limit int) []Hit {
	if limit <= 0 {
		limit = 5
	}
	vec := Embed(query)
	hits := make([]Hit, 0, len(rows))
	for _, row := range rows {
		if score := Cosine(vec, row.Vec); score >= minScore {
			hits = append(hits, Hit{Path: row.Path, Line: row.Start, Text: row.Text, IngestedAt: row.IngestedAt, Score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}
