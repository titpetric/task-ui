package runner

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/folder"
)

// workspace returns the folder and the directory of the request's workspace: the one it names, else the named workspace of WorkspaceOf or the folder, "" for none.
func (m *Manager) workspace(ctx context.Context, req Request) (string, string) {
	if req.NoWorkspace {
		return "", ""
	}
	if req.Workspace != "" {
		if m.opts.Root != "" && filepath.Clean(req.Workspace) == filepath.Clean(m.opts.Root) {
			return model.Default, req.Workspace
		}
		return filepath.Base(req.Workspace), req.Workspace
	}
	of := req.WorkspaceOf
	if of == "" && req.Folder != nil {
		of = req.Folder.ID
	}
	if of == "" || m.opts.Workspaces == nil {
		return "", ""
	}
	top, _, _ := strings.Cut(of, "/")
	if top != model.Default {
		if _, err := m.opts.Workspaces.GetByFolder(ctx, top); err == nil {
			return top, folder.WorkspaceDir(m.opts.Root, top)
		}
	}
	if _, err := m.opts.Workspaces.GetByFolder(ctx, model.Default); err != nil {
		return "", ""
	}
	return model.Default, m.opts.Root
}

// WorkspaceID returns the ID of the workspace row a run of req takes, as Start finds it, "" for none or an instance job.
func (m *Manager) WorkspaceID(ctx context.Context, req Request) string {
	name, _ := m.workspace(ctx, req)
	return m.workspaceID(ctx, name)
}

// home returns the home of a workspace, by its folder, the HOME of its runs: "" for none.
func (m *Manager) home(ctx context.Context, name string) string {
	if name == "" || m.opts.Workspaces == nil {
		return ""
	}
	return folder.HomeDir(m.opts.Root, name)
}

// dirOf returns the directory of a folder ID, as the layout places it among the named workspaces.
func (m *Manager) dirOf(ctx context.Context, id string) string {
	var named []string
	if m.opts.Workspaces != nil {
		named, _ = m.opts.Workspaces.Folders(ctx)
	}
	return folder.Dir(m.opts.Root, folder.ScanWorkspaces(m.opts.Root, named), id)
}

// workspaceID returns the ID of the workspace row of a folder, "" for none.
func (m *Manager) workspaceID(ctx context.Context, name string) string {
	if name == "" || m.opts.Workspaces == nil {
		return ""
	}
	workspace, err := m.opts.Workspaces.GetByFolder(ctx, name)
	if err != nil {
		return ""
	}
	return workspace.ID
}
