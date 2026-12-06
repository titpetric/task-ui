package ask

import (
	"math"
	"sort"
	"strings"

	"github.com/titpetric/task-ui/storage"
)

// bm25 is the term saturation k1 and the length normalisation b of the score.
const (
	k1 = 1.2
	b  = 0.75
)

// Rank returns the limit chunks of rows that best answer query, scored by BM25 over their terms.
func Rank(query string, rows []storage.AskChunkRow, limit int) []Hit {
	if limit <= 0 {
		limit = 5
	}
	terms := unique(Terms(query))
	if len(terms) == 0 || len(rows) == 0 {
		return nil
	}
	counts := make([]map[string]int, len(rows))
	length := make([]float64, len(rows))
	df := make(map[string]int, len(terms))
	total := 0.0
	for i, row := range rows {
		before := total
		freq := map[string]int{}
		weigh := func(words []string, weight int) {
			for _, term := range words {
				freq[term] += weight
				total += float64(weight)
			}
		}
		weigh(Terms(row.Text), 1)
		weigh(Terms(row.Path), 2)
		weigh(Terms(heading(row.Text)), 1)
		counts[i] = freq
		length[i] = total - before
		for _, term := range terms {
			if freq[term] > 0 {
				df[term]++
			}
		}
	}
	avg := total / float64(len(rows))
	idf := make([]float64, len(terms))
	for i, term := range terms {
		idf[i] = math.Log(1 + (float64(len(rows))-float64(df[term])+0.5)/(float64(df[term])+0.5))
	}
	hits := make([]Hit, 0, len(rows))
	for i, row := range rows {
		score := 0.0
		for j, term := range terms {
			f := float64(counts[i][term])
			if f == 0 {
				continue
			}
			score += idf[j] * f * (k1 + 1) / (f + k1*(1-b+b*length[i]/avg))
		}
		if score > 0 {
			hits = append(hits, Hit{Path: row.Path, Line: row.Start, Text: row.Text, IngestedAt: row.IngestedAt, Score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

// heading returns the first line of text, the line a chunk is titled by.
func heading(text string) string {
	if cut := strings.IndexByte(text, '\n'); cut >= 0 {
		return text[:cut]
	}
	return text
}

// unique returns words without a repeat, in order.
func unique(words []string) []string {
	seen := make(map[string]bool, len(words))
	out := make([]string, 0, len(words))
	for _, word := range words {
		if seen[word] {
			continue
		}
		seen[word] = true
		out = append(out, word)
	}
	return out
}
