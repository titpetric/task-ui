package app

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/phpfront"
)

// askBuild serialises index builds, so a rebuild and a start do not walk one tree at once.
var askBuild sync.Mutex

// askDB is the database a workspace's ask index lives in.
func askDB(root, workspace string) string {
	return filepath.Join(folder.AgentDataDir(root, workspace), "index", "ask.db")
}

// askIndexed reports whether a workspace has an ask database to answer from.
func askIndexed(root, workspace string) bool {
	if root == "" || workspace == "" {
		return false
	}
	_, err := os.Stat(askDB(root, workspace))
	return err == nil
}

// buildAsk indexes a workspace's agent-data into its ask database, one build at a time.
func buildAsk(ctx context.Context, root, workspace string) (phpfront.AskStats, error) {
	if root == "" || workspace == "" {
		return phpfront.AskStats{}, errors.New("no workspace")
	}
	home := folder.AgentDataDir(root, workspace)
	if _, err := os.Stat(home); err != nil {
		return phpfront.AskStats{}, err
	}
	askBuild.Lock()
	defer askBuild.Unlock()
	stats, err := ask.Index(ctx, home, askDB(root, workspace))
	return phpfront.AskStats{Files: stats.Files, Changed: stats.Changed, Removed: stats.Removed, Chunks: stats.Chunks, Symbols: stats.Symbols}, err
}

// triggerAskIndexes builds the index of every workspace that has an agent-data directory.
func triggerAskIndexes(ctx context.Context, root string, folders []string) {
	if root == "" {
		return
	}
	for _, workspace := range folders {
		if _, err := os.Stat(folder.AgentDataDir(root, workspace)); err != nil {
			continue
		}
		stats, err := buildAsk(ctx, root, workspace)
		if err != nil {
			slog.Error("the ask index failed", "workspace", workspace, "err", err)
			continue
		}
		slog.Info("ask indexed", "workspace", workspace, "files", stats.Files, "chunks", stats.Chunks)
	}
}
