package api

import (
	"net/http"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/internal/permission"
)

// every returns the catalogue a target resolves through: Steps when set, else Catalogue.
func (h *Handlers) every() folder.Catalogue {
	if h.opts.Steps != nil {
		return h.opts.Steps
	}
	return h.opts.Catalogue
}

// visibleFolder returns a folder the user may see, or nil.
func (h *Handlers) visibleFolder(user *model.User, id string) *folder.Folder {
	f := h.every().Find(id)
	if f == nil || !user.CanSee(f.ID) {
		return nil
	}
	return f
}

// permissions returns what the user of a request may do.
func (h *Handlers) permissions(r *http.Request) permission.Set {
	user := access.UserFrom(r.Context())
	if h.opts.Users == nil {
		return permission.Set{User: user}
	}
	return h.opts.Users.Permissions(r.Context(), user)
}

// can reports whether the request's user may do what a path of config/permissions.yml names.
func (h *Handlers) can(r *http.Request, path string) bool {
	return h.permissions(r).Allowed(path)
}

// require refuses a request with 403 unless the user may do path, and reports whether they may.
func (h *Handlers) require(w http.ResponseWriter, r *http.Request, path string) bool {
	if h.can(r, path) {
		return true
	}
	fail(w, http.StatusForbidden, "you need the "+path+" permission")
	return false
}

// canRun reports whether the request's user may run a job; a shell job needs shell.
func (h *Handlers) canRun(r *http.Request, f *folder.Folder, job *folder.Job) bool {
	set := h.permissions(r)
	if job.IsShell() && !set.Allowed("shell") {
		return false
	}
	// A command on a host takes the hosts permission, which no allow
	// list of the root opens.
	if job.IsHost() {
		return f != nil && set.Allowed("hosts")
	}
	return f != nil && job != nil && set.Run(f.ID, f.Allow, job.Allow)
}

// target resolves the folder and job a request names; a problem says why not.
func (h *Handlers) target(r *http.Request, folderID, jobID string) (*folder.Folder, *folder.Job, string) {
	f, job, _, problem := h.targetIn(r, folderID, "", jobID)
	return f, job, problem
}

// targetIn resolves a job of dir inside a folder, returning the folder, job, run dir and a problem.
func (h *Handlers) targetIn(r *http.Request, folderID, dir, jobID string) (*folder.Folder, *folder.Job, string, string) {
	return jobIn(h.visibleFolder(access.UserFrom(r.Context()), folderID), dir, jobID)
}

// jobIn resolves a job of dir in a folder already resolved; a nil folder is none.
func jobIn(f *folder.Folder, dir, jobID string) (*folder.Folder, *folder.Job, string, string) {
	if f == nil {
		return nil, nil, "", "no such folder"
	}
	sub := f.Sub(dir)
	if sub == nil {
		return f, nil, "", "no such directory"
	}
	job := sub.Job(jobID)
	if job == nil {
		return f, nil, "", "no such job"
	}
	if job.Dir == "" {
		return f, job, "", ""
	}
	at, ok := f.Path(job.Dir)
	if !ok {
		return f, nil, "", "no such directory"
	}
	return f, job, at, ""
}
