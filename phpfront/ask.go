package phpfront

import (
	"github.com/titpetric/phpscript/model"
)

// AskHit is a chunk of an ask index that matches a question, with the workspace, project, file, lines and ingest time behind it.
type AskHit struct {
	Workspace  string
	Project    string
	Prefix     string
	Path       string
	Line       int
	End        int
	Text       string
	IngestedAt string
	Score      float64
}

// AskStats counts the files and chunks an ask index build read and wrote.
type AskStats struct {
	Files   int
	Changed int
	Removed int
	Chunks  int
	Symbols int
}

// askStats is an index build as a PHP array, the error as the line a page prints.
func askStats(stats AskStats, err error) *model.Array {
	said := ""

	if err != nil {
		said = err.Error()
	}

	return phpMap(
		"files", int64(stats.Files),
		"changed", int64(stats.Changed),
		"removed", int64(stats.Removed),
		"chunks", int64(stats.Chunks),
		"symbols", int64(stats.Symbols),
		"error", said,
	)
}

// askHits is the chunks of an ask answer as a PHP array, best first.
func askHits(hits []AskHit) *model.Array {
	out := model.NewArraySize(len(hits))
	for _, hit := range hits {
		out.Append(phpMap(
			"workspace", hit.Workspace,
			"project", hit.Project,
			"prefix", hit.Prefix,
			"path", hit.Path,
			"line", int64(hit.Line),
			"end", int64(hit.End),
			"text", hit.Text,
			"ingested_at", hit.IngestedAt,
			"score", hit.Score,
		))
	}
	return out
}
