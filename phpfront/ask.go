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

// AskSource is one document that supports an ask answer, with the full text a reader or Claude needs.
type AskSource struct {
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

// AskAnswer is a generated answer from the sources one ask question retrieved.
type AskAnswer struct {
	Answer  string
	Error   string
	Sources []AskSource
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

// askAnswer is a generated answer as a PHP array, with the document sources it cites.
func askAnswer(answer AskAnswer) *model.Array {
	sources := model.NewArraySize(len(answer.Sources))
	for _, source := range answer.Sources {
		sources.Append(phpMap(
			"workspace", source.Workspace,
			"project", source.Project,
			"prefix", source.Prefix,
			"path", source.Path,
			"line", int64(source.Line),
			"end", int64(source.End),
			"text", source.Text,
			"ingested_at", source.IngestedAt,
			"score", source.Score,
		))
	}
	return phpMap(
		"answer", answer.Answer,
		"error", answer.Error,
		"sources", sources,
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
