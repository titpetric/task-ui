// Package migration moves a task-ui data directory to the tree and agent-data layout.
package migration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/agentdata"
	"github.com/titpetric/task-ui/internal/folder"
)

// Options names what the migration reads and where it writes.
type Options struct {
	// Root is the workspaces directory.
	Root string
	// Data is the data directory that holds the bare repositories and the
	// directory of what the root held before the layout.
	Data string
	// Workspaces is every workspace row.
	Workspaces []model.Workspace
	// Projects writes the row of a checkout that has none.
	Projects interface {
		Create(ctx context.Context, project *model.Project) error
		List(ctx context.Context) ([]model.Project, error)
	}
	// Log receives what was moved; nil writes to slog.Default.
	Log *slog.Logger
}

// Run moves every workspace to the tree and agent-data layout and seeds its context; an already moved workspace is left alone.
func Run(ctx context.Context, opts Options) error {
	if opts.Root == "" || opts.Data == "" {
		return errors.New("the migration needs the workspaces root and the data directory")
	}
	if opts.Projects == nil {
		return errors.New("the migration needs project storage")
	}
	log := opts.Log
	if log == nil {
		log = slog.Default()
	}
	if err := os.MkdirAll(opts.Root, 0o755); err != nil {
		return err
	}
	if err := moveLegacyRoot(log, opts); err != nil {
		return err
	}
	projects, err := opts.Projects.List(ctx)
	if err != nil {
		return err
	}
	for _, workspace := range opts.Workspaces {
		if err := migrateWorkspace(ctx, opts, log, workspace, projects); err != nil {
			return fmt.Errorf("%s: %w", workspace.Folder, err)
		}
	}
	return nil
}

// migrateWorkspace moves one workspace to the layout, then seeds its context.
func migrateWorkspace(ctx context.Context, opts Options, log *slog.Logger, workspace model.Workspace, projects []model.Project) error {
	wsDir := folder.WorkspaceDir(opts.Root, workspace.Folder)
	if err := os.MkdirAll(wsDir, 0o755); err != nil {
		return err
	}
	agentDir := folder.AgentDataDir(opts.Root, workspace.Folder)
	treeDir := folder.TreeDir(opts.Root, workspace.Folder)
	homeOld, srcOld := filepath.Join(wsDir, "home"), filepath.Join(wsDir, "src")
	if !isDir(agentDir) && isDir(homeOld) {
		if err := os.Rename(homeOld, agentDir); err != nil {
			return err
		}
		log.Info("workspace home moved", "workspace", workspace.Folder, "to", agentDir)
	}
	if !isDir(treeDir) && isDir(srcOld) {
		if err := os.Rename(srcOld, treeDir); err != nil {
			return err
		}
		log.Info("workspace source moved", "workspace", workspace.Folder, "to", treeDir)
	}
	if isDir(srcOld) {
		if err := merge(srcOld, treeDir); err != nil {
			return err
		}
	}
	if isDir(homeOld) {
		log.Warn("a workspace home stays beside its agent-data", "workspace", workspace.Folder, "home", homeOld)
	}
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(treeDir, 0o755); err != nil {
		return err
	}
	if err := moveStray(treeDir, log, workspaceNames(opts)); err != nil {
		return err
	}
	if err := treeProjects(ctx, opts, log, workspace, projects, treeDir); err != nil {
		return err
	}
	if err := writeIndex(treeDir, agentDir); err != nil {
		return err
	}
	return seed(ctx, opts, log, agentdata.Workspace, workspace.ID, agentDir, "seed the workspace context")
}

// treeProjects lays out every project under a workspace's tree and seeds its context.
func treeProjects(ctx context.Context, opts Options, log *slog.Logger, workspace model.Workspace, projects []model.Project, treeDir string) error {
	entries, err := os.ReadDir(treeDir)
	if err != nil {
		return err
	}
	byFolder := map[string]*model.Project{}
	for i := range projects {
		byFolder[projects[i].Folder] = &projects[i]
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		rootDir := filepath.Join(treeDir, name)
		checkout := filepath.Join(rootDir, folder.Checkout)
		contextDir := filepath.Join(rootDir, folder.Home)
		if !isDir(contextDir) {
			if err := nest(rootDir, checkout); err != nil {
				return err
			}
			log.Info("project source moved", "project", name, "to", checkout)
		}
		if err := os.MkdirAll(contextDir, 0o755); err != nil {
			return err
		}
		id := folder.Join(workspace.Folder, name)
		project := byFolder[id]
		if project == nil {
			project = &model.Project{Folder: id, WorkspaceID: workspace.ID, Title: name, SourceURL: gitOrigin(checkout)}
			if err := opts.Projects.Create(ctx, project); err != nil {
				return err
			}
			log.Info("project registered", "folder", id, "source", project.SourceURL)
		}
		if err := seed(ctx, opts, log, agentdata.Project, project.ID, contextDir, "seed the project context"); err != nil {
			return err
		}
	}
	return nil
}

// seed renders, commits and pushes the context of a workspace or project, logging a failed push.
func seed(ctx context.Context, opts Options, log *slog.Logger, kind agentdata.Kind, id, dir, message string) error {
	if err := agentdata.Render(kind, dir); err != nil {
		return err
	}
	if err := agentdata.Commit(ctx, dir, message); err != nil {
		return err
	}
	if err := agentdata.Remote(ctx, opts.Data, string(kind[:1])+id, dir); err != nil {
		log.Warn("context remote not pushed", "dir", dir, "err", err)
	}
	return nil
}

// writeIndex replaces the generated tree of a workspace with one list of its projects.
func writeIndex(treeDir, agentDir string) error {
	entries, err := os.ReadDir(treeDir)
	if err != nil {
		return err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("# Tree\n\nGenerated by task-ui. Replace, do not append.\n\n")
	for _, name := range names {
		checkout := "no checkout"
		if isDir(filepath.Join(treeDir, name, folder.Checkout)) {
			checkout = "tree/" + name + "/tree"
		}
		fmt.Fprintf(&b, "- `%s` %s\n", name, checkout)
	}
	if len(names) == 0 {
		b.WriteString("- no projects yet\n")
	}
	at := filepath.Join(agentDir, "index", "tree.md")
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return err
	}
	return os.WriteFile(at, []byte(b.String()), 0o644)
}

// moveLegacyRoot moves what the root holds besides workspace directories into data/legacy-root.
func moveLegacyRoot(log *slog.Logger, opts Options) error {
	entries, err := os.ReadDir(opts.Root)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	named := workspaceNames(opts)
	for _, entry := range entries {
		name := entry.Name()
		// home and src are the layouts the migration reads and writes; agent-data and tree are the names it moves them to.
		if strings.HasPrefix(name, ".") || name == "home" || name == "src" || name == folder.Home || name == folder.Src || named[name] {
			continue
		}
		to := filepath.Join(opts.Data, "legacy-root", name)
		if _, err := os.Stat(to); err == nil {
			log.Warn("a legacy root entry exists already", "name", name, "at", to)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		from := filepath.Join(opts.Root, name)
		if err := os.Rename(from, to); err != nil {
			// A root that is a mount point or holds one cannot be renamed across file systems; it is the layout already.
			if errors.Is(err, syscall.EXDEV) || errors.Is(err, syscall.EBUSY) {
				log.Warn("a legacy root entry stays on its file system", "name", name, "from", from, "to", to)
				continue
			}
			return err
		}
		log.Info("legacy root entry moved", "name", name, "to", to)
	}
	return nil
}

// moveStray moves a checkout left directly under a workspace into its tree; a directory that is a workspace is left.
func moveStray(treeDir string, log *slog.Logger, named map[string]bool) error {
	wsDir := filepath.Dir(treeDir)
	entries, err := os.ReadDir(wsDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") || name == folder.Home || name == folder.Checkout || named[name] {
			continue
		}
		from, to := filepath.Join(wsDir, name), filepath.Join(treeDir, name)
		if _, err := os.Stat(to); err == nil {
			continue
		}
		if err := os.Rename(from, to); err != nil {
			if errors.Is(err, syscall.EXDEV) || errors.Is(err, syscall.EBUSY) {
				log.Warn("a stray checkout stays on its file system", "from", from, "to", to)
				continue
			}
			return err
		}
		log.Info("stray checkout moved", "from", from, "to", to)
	}
	return nil
}

// workspaceNames returns the folders of the workspaces and the directories under the root that hold one.
func workspaceNames(opts Options) map[string]bool {
	var folders []string
	for _, workspace := range opts.Workspaces {
		folders = append(folders, workspace.Folder)
	}
	named := map[string]bool{}
	for _, name := range folder.ScanWorkspaces(opts.Root, folders) {
		named[name] = true
	}
	return named
}

// nest moves a checkout into a directory of its own, at <name>/tree.
func nest(rootDir, checkout string) error {
	tmp := filepath.Join(filepath.Dir(rootDir), "."+filepath.Base(rootDir)+".migrate")
	if err := os.Rename(rootDir, tmp); err != nil {
		return err
	}
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return err
	}
	if err := os.Rename(tmp, checkout); err != nil {
		_ = os.Rename(tmp, rootDir)
		return err
	}
	return nil
}

// merge moves every entry of from into to, keeping one already there.
func merge(from, to string) error {
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		target := filepath.Join(to, entry.Name())
		if _, err := os.Stat(target); err == nil {
			continue
		}
		if err := os.MkdirAll(to, 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(from, entry.Name()), target); err != nil {
			return err
		}
	}
	return os.RemoveAll(from)
}

// gitOrigin returns the URL of a checkout's origin, "" for none.
func gitOrigin(dir string) string {
	cmd := exec.Command("git", "-C", dir, "remote", "get-url", "origin")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// isDir reports whether path is a directory.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
