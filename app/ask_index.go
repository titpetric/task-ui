package app

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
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

// buildAsk indexes a workspace's context and its projects' checkouts into its ask database, one build at a time.
func buildAsk(ctx context.Context, root, workspace string) (phpfront.AskStats, error) {
	if root == "" || workspace == "" {
		return phpfront.AskStats{}, errors.New("no workspace")
	}
	roots := workspaceRoots(root, workspace)
	if len(roots) == 0 {
		return phpfront.AskStats{}, errors.New("no workspace")
	}
	askBuild.Lock()
	defer askBuild.Unlock()
	stats, err := ask.IndexRoots(ctx, roots, askDB(root, workspace))
	return phpfront.AskStats{Files: stats.Files, Changed: stats.Changed, Removed: stats.Removed, Chunks: stats.Chunks, Symbols: stats.Symbols}, err
}

// workspaceRoots returns the trees of a workspace an index reads: its context, project contexts and project checkouts.
func workspaceRoots(root, workspace string) []ask.Root {
	var roots []ask.Root
	var contexts []string
	repo := folder.SrcDir(root, workspace)
	entries, err := os.ReadDir(repo)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			checkout := filepath.Join(repo, entry.Name())
			if !isDir(checkout) {
				continue
			}
			roots = append(roots, ask.Root{Workspace: workspace, Project: entry.Name(), Prefix: folder.Join(workspace, entry.Name()), Dir: checkout})
			if context := folder.ProjectAgentDataDir(root, workspace, entry.Name()); isDir(context) {
				prefix := folder.Join(workspace, folder.Home+"/"+entry.Name())
				roots = append(roots, ask.Root{Workspace: workspace, Project: entry.Name(), Prefix: prefix, Dir: context})
				contexts = append(contexts, entry.Name())
			}
		}
	}
	if home := folder.AgentDataDir(root, workspace); isDir(home) {
		roots = append(roots, ask.Root{Workspace: workspace, Prefix: folder.HomeID(workspace), Dir: home, Exclude: contexts})
	}
	return roots
}

// isDir reports whether path is a directory.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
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
