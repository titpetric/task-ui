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

// AskIndexed reports whether a workspace has an ask index to answer from.
func (h *FrontHost) AskIndexed(_ context.Context, workspace string) bool {
	return askIndexed(h.Root, workspace)
}

// BuildAskIndex indexes a workspace's agent-data and returns the file and chunk counts.
func (h *FrontHost) BuildAskIndex(ctx context.Context, workspace string) (phpfront.AskStats, error) {
	return buildAsk(ctx, h.Root, workspace)
}

// Ask returns the chunks of a workspace's ask index that match a question, best first.
func (h *FrontHost) Ask(ctx context.Context, workspace, query string, limit int) []phpfront.AskHit {
	if h.Root == "" || workspace == "" || strings.TrimSpace(query) == "" {
		return nil
	}
	path := filepath.Join(folder.AgentDataDir(h.Root, workspace), "index", "ask.db")
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	store, err := storage.OpenAsk(ctx, path, ask.Migrations())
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
		out = append(out, phpfront.AskHit{
			Workspace: hit.Workspace, Project: hit.Project, Prefix: hit.Prefix, Path: hit.Path,
			Line: hit.Line, End: hit.End, Text: hit.Text, IngestedAt: hit.IngestedAt, Score: hit.Score,
		})
	}
	return out
}
