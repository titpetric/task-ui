package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/phpfront"
	"github.com/titpetric/task-ui/storage"
)

// Ask returns the chunks of a workspace's ask index that match a question, best first.
func (h *FrontHost) Ask(ctx context.Context, workspace, query string, limit int) []phpfront.AskHit {
	if h.Root == "" || workspace == "" || strings.TrimSpace(query) == "" {
		return nil
	}
	path := filepath.Join(folder.AgentDataDir(h.Root, workspace), "index", "ask.db")
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	store, err := storage.OpenAsk(ctx, path)
	if err != nil {
		return nil
	}
	defer store.Close()
	rows, err := store.Chunks(ctx)
	if err != nil {
		return nil
	}
	hits := ask.Rank(query, rows, limit)
	out := make([]phpfront.AskHit, 0, len(hits))
	for _, hit := range hits {
		out = append(out, phpfront.AskHit{Path: hit.Path, Line: hit.Line, Text: hit.Text, IngestedAt: hit.IngestedAt, Score: hit.Score})
	}
	return out
}
