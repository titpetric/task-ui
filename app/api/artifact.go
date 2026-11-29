package api

import (
	"io"
	"net/http"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/storage"
)

// listArtifacts returns the artifacts the user may see, newest first.
func (h *Handlers) listArtifacts(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "artifact/view") {
		return
	}
	user := access.UserFrom(r.Context())
	q := r.URL.Query()
	filter := storage.ArtifactFilter{RunID: q.Get("run"), Folder: q.Get("folder"), Job: q.Get("job"), Limit: queryInt(r, "limit", 100)}
	artifacts, err := h.opts.Artifacts.List(r.Context(), filter)
	if err != nil {
		failErr(w, err)
		return
	}
	visible := []model.Artifact{}
	scope, scoped := h.workspaceScope(r)
	for _, artifact := range artifacts {
		if user.SeesArtifact(&artifact) && inScope(artifact.WorkspaceID, scoped, scope) && h.threadPathAllowed(r, artifact.Name, artifact.Path) {
			visible = append(visible, artifact)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"artifacts": visible})
}

// artifactOf returns the artifact a route names, when the user may see it.
func (h *Handlers) artifactOf(r *http.Request) (*model.Artifact, error) {
	artifact, err := h.opts.Artifacts.Get(r.Context(), param(r, "id"))
	if err != nil {
		return nil, err
	}
	if !access.UserFrom(r.Context()).SeesArtifact(artifact) || !h.threadPathAllowed(r, artifact.Name, artifact.Path) {
		return nil, storage.ErrNotFound
	}
	return artifact, nil
}

// threadPathAllowed reports whether the reader may see a path of the tree: threads/<id>/ takes the thread's reader.
func (h *Handlers) threadPathAllowed(r *http.Request, rels ...string) bool {
	for _, rel := range rels {
		parts := strings.Split(strings.Trim(rel, "/"), "/")
		at := slices.Index(parts, "threads")
		if at < 0 || at+1 >= len(parts) {
			continue
		}
		if h.opts.Board == nil {
			return false
		}
		note, err := h.opts.Board.Notes.Get(r.Context(), parts[at+1])
		if err != nil {
			return false
		}
		user := access.UserFrom(r.Context())
		if user == nil || (!user.CanAdmin() && note.UserID != user.ID) {
			return false
		}
	}
	return true
}

// downloadArtifact serves an artifact's file.
func (h *Handlers) downloadArtifact(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "artifact/view") {
		return
	}
	artifact, err := h.artifactOf(r)
	if err != nil {
		failErr(w, err)
		return
	}
	file, err := h.opts.Runner.OpenArtifact(artifact)
	if err != nil {
		fail(w, http.StatusNotFound, "the file is gone")
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", artifact.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+path.Base(artifact.Name)+`"`)
	w.Header().Set("Content-Length", strconv.FormatInt(artifact.ByteSize, 10))
	_, _ = io.Copy(w, file)
}

// deleteArtifact removes an artifact, and its file when the run's
// directory holds it; a version in the artifact store stays in its history.
// Takes artifact/delete.
func (h *Handlers) deleteArtifact(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "artifact/delete") {
		return
	}
	artifact, err := h.artifactOf(r)
	if err != nil {
		failErr(w, err)
		return
	}
	if artifact.CommitID == "" {
		_ = os.Remove(h.opts.Runner.ArtifactPath(artifact))
	}
	if err := h.opts.Artifacts.Delete(r.Context(), artifact.ID); err != nil {
		failErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// emptyPhrase is what a caller writes to empty the tree: the request does what
// the body says, word for word, so a `DELETE /api/artifacts` that meant one
// file and emptied everything cannot happen again.
const emptyPhrase = "delete all artifacts"

// emptyArtifacts deletes every artifact, the files and their history with
// them. It is a POST to /artifacts/empty, not a DELETE of /artifacts: a
// delete of the collection reads like a delete of one entry, and nothing in
// the request's path says the whole tree goes, so the body carries the
// phrase and a caller that does not mean it is refused. Takes
// artifact/delete.
func (h *Handlers) emptyArtifacts(w http.ResponseWriter, r *http.Request) {
	if !h.require(w, r, "artifact/delete") {
		return
	}
	var req struct {
		Confirm string `json:"confirm"`
	}
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, `a body is needed: {"confirm":"`+emptyPhrase+`"}`)
		return
	}
	if req.Confirm != emptyPhrase {
		fail(w, http.StatusBadRequest, `confirm must be "`+emptyPhrase+`"`)
		return
	}
	if err := h.opts.Runner.EmptyArtifacts(r.Context()); err != nil {
		failErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
