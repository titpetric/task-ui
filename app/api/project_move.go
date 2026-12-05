package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/runner"
)

// ProjectMoved answers a move: the project under its new ID and the rows that still name the old one.
type ProjectMoved struct {
	*model.Project
	Left []model.FolderRef `json:"left"`
}

// moveTarget returns the ID a project takes in a workspace, or why it may not move.
func (h *Handlers) moveTarget(r *http.Request, id, ws string) (string, int, string) {
	ctx := r.Context()
	if ws == "" || ws == model.Default {
		return "", http.StatusBadRequest, "pick a workspace: the instance has none"
	}
	if _, err := h.opts.Workspaces.GetByFolder(ctx, id); err == nil {
		return "", http.StatusConflict, id + " is a workspace: a workspace does not move"
	}
	from, last := model.Default, id
	if top, rest, nested := strings.Cut(id, "/"); nested {
		if _, err := h.opts.Workspaces.GetByFolder(ctx, top); err != nil || strings.Contains(rest, "/") {
			return "", http.StatusBadRequest, "only a project at the top of a workspace moves; " + id + " is a folder inside one"
		}
		from, last = top, rest
	}
	if from == model.Default {
		return "", http.StatusBadRequest, "only a project in a workspace moves"
	}
	if ws == from {
		return id, 0, ""
	}
	if folder.Reserved(ws) || folder.IsHome(h.workspaceFolders(ctx), id) {
		return "", http.StatusBadRequest, reservedRefused
	}
	if _, err := h.opts.Workspaces.GetByFolder(ctx, ws); err != nil {
		return "", http.StatusConflict, "there is no workspace named " + ws
	}
	to := ws + "/" + last
	if model.IsReserved(to) || folder.Reserved(last) {
		return "", http.StatusBadRequest, reservedRefused
	}
	if _, err := h.opts.Projects.GetByFolder(ctx, to); err == nil {
		return "", http.StatusConflict, "a project " + to + " exists already"
	}
	if _, err := os.Lstat(h.dirOf(ctx, to)); err == nil {
		return "", http.StatusConflict, to + " exists in the workspace already"
	}
	return to, 0, ""
}

// moveProject moves a project's checkout, row and folder grants; a failed step is undone.
func (h *Handlers) moveProject(w http.ResponseWriter, r *http.Request, project *model.Project, to string) {
	ctx, from := r.Context(), project.Folder
	if h.opts.Runner != nil {
		release, err := h.opts.Runner.Freeze(from)
		if errors.Is(err, runner.ErrBusy) {
			fail(w, http.StatusConflict, from+" has a run in progress: move it after the run ends")
			return
		}
		if err != nil {
			failErr(w, err)
			return
		}
		defer release()
	}
	src, dst := filepath.Dir(h.dirOf(ctx, from)), filepath.Dir(h.dirOf(ctx, to))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		failErr(w, err)
		return
	}
	if err := os.Rename(src, dst); err != nil {
		if errors.Is(err, syscall.EXDEV) {
			fail(w, http.StatusConflict, "the workspace is on another file system; task-ui moves a project by renaming it and can't copy it")
			return
		}
		failErr(w, err)
		return
	}
	undo := func() {
		project.Folder = from
		if err := os.Rename(dst, src); err != nil {
			slog.Error("moving a project back", "from", to, "to", from, "err", err)
		}
	}
	project.Folder = to
	project.WorkspaceID = h.workspaceIDOf(ctx, to)
	if err := h.saveProject(ctx, project); err != nil {
		undo()
		failErr(w, err)
		return
	}
	if h.opts.Users != nil {
		if _, err := h.opts.Users.MoveFolder(ctx, from, to); err != nil {
			_, _ = h.opts.Users.MoveFolder(ctx, to, from)
			undo()
			_ = h.saveProject(ctx, project)
			failErr(w, err)
			return
		}
	}
	left := []model.FolderRef{}
	if h.opts.FolderRefs != nil {
		refs, err := h.opts.FolderRefs.Under(ctx, from)
		if err != nil {
			slog.Warn("listing what a move leaves", "folder", from, "err", err)
		} else {
			left = refs
		}
	}
	slog.Info("project moved", "from", from, "to", to, "left", len(left))
	writeJSON(w, http.StatusOK, ProjectMoved{Project: project, Left: left})
}

// saveProject writes a project row back by its ID, or makes it.
func (h *Handlers) saveProject(ctx context.Context, project *model.Project) error {
	if project.ID == "" {
		return h.opts.Projects.Create(ctx, project)
	}
	return h.opts.Projects.Update(ctx, project)
}
