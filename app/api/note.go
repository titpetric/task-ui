package api

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"github.com/titpetric/task-ui/app/model"
	artifactstore "github.com/titpetric/task-ui/feature/artifacts"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/storage"
)

// board returns the notes board, or answers 404 when notes are off.
func (h *Handlers) board(w http.ResponseWriter) bool {
	if h.opts.Board == nil {
		fail(w, http.StatusNotFound, "notes aren't available on this instance")
		return false
	}
	return true
}

// anyMatch reads * as no filter.
func anyMatch(value string) string {
	if value == "*" {
		return ""
	}
	return value
}

// writeThreads answers the threads a filter lists, each with its replies.
func (h *Handlers) writeThreads(w http.ResponseWriter, r *http.Request, filter storage.NoteFilter, keep ...func(model.Note) bool) {
	notes, err := h.opts.Board.Notes.List(r.Context(), filter)
	if err != nil {
		failErr(w, err)
		return
	}
	for _, ok := range keep {
		notes = slices.DeleteFunc(notes, func(note model.Note) bool { return !ok(note) })
	}
	ids := make([]string, len(notes))
	for i, note := range notes {
		ids[i] = note.ID
	}
	replies, err := h.opts.Board.Notes.Replies(r.Context(), ids)
	if err != nil {
		failErr(w, err)
		return
	}
	views := make([]ThreadView, 0, len(notes))
	for _, note := range notes {
		views = append(views, ThreadView{Note: note, Replies: append(replies[note.ID][:0:0], replies[note.ID]...)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"threads": views})
}

// commentThread replies in a thread, a run's token in its own thread alone, and moves its instruction.
func (h *Handlers) commentThread(w http.ResponseWriter, r *http.Request) {
	thread := access.RunThread(r.Context())
	if thread != "" && param(r, "id") != thread {
		fail(w, http.StatusForbidden, "a prompt's run replies in its own thread, note "+thread+", alone")
		return
	}
	if thread != "" && !h.require(w, r, "prompt/edit") {
		return
	}
	if thread == "" && !h.require(w, r, "note/edit") {
		return
	}
	if !h.board(w) {
		return
	}
	var req CommentRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	comment := h.opts.Board.Comment
	if thread != "" {
		comment = h.opts.Board.AnswerThread
	}
	note, err := comment(r.Context(), access.UserFrom(r.Context()), param(r, "id"), req.Body, req.State)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, note)
}

// deleteThread removes a thread and its replies, and refuses one a run is working.
func (h *Handlers) deleteThread(w http.ResponseWriter, r *http.Request) {
	if !h.board(w) {
		return
	}
	user := access.UserFrom(r.Context())
	note, err := h.opts.Board.Notes.Get(r.Context(), param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	// A prompt takes prompt/delete, any other note note/delete; either
	// way someone else's note is an admin's.
	allowed := h.can(r, "note/delete")
	if note.IsPrompt() && note.ParentID == "" {
		allowed = h.can(r, "prompt/delete")
	}
	if !allowed || (note.UserName != user.Name && !user.CanAdmin()) {
		fail(w, http.StatusForbidden, "only the note's author or an admin can delete it")
		return
	}
	if note.State == model.NoteWorking {
		fail(w, http.StatusConflict, "stop the run before deleting the thread")
		return
	}
	if h.opts.Board.Live != nil {
		thread := note.ID
		if note.ParentID != "" {
			thread = note.ParentID
		}
		h.opts.Board.Live.Remove(r.Context(), thread)
	}
	if err := h.opts.Board.Notes.Delete(r.Context(), note.ID); err != nil {
		failErr(w, err)
		return
	}
	h.deleteThreadArtifacts(r, note)
	w.WriteHeader(http.StatusNoContent)
}

// restartThread rolls a thread back to an agent's reply and asks the question that reply answered again.
func (h *Handlers) restartThread(w http.ResponseWriter, r *http.Request) {
	if !h.board(w) {
		return
	}
	ctx := r.Context()
	note, err := h.opts.Board.Notes.Get(ctx, param(r, "id"))
	if err != nil {
		failErr(w, err)
		return
	}
	if note.ParentID == "" || note.Agent == "" || note.RunID == "" {
		fail(w, http.StatusBadRequest, "restart works on an agent's reply with a run")
		return
	}
	if note.State == model.NoteWorking {
		fail(w, http.StatusConflict, "the reply is still working; stop it first")
		return
	}
	allowed := h.require(w, r, "note/edit")
	if note.IsPrompt() {
		allowed = h.require(w, r, "prompt/edit")
	}
	if !allowed {
		return
	}
	if h.opts.Runs == nil {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	run, err := h.opts.Runs.Get(ctx, note.RunID)
	if err != nil {
		failErr(w, err)
		return
	}
	if !run.IsNote() && !run.IsPrompt() {
		fail(w, http.StatusBadRequest, "the reply's run is not a prompt")
		return
	}
	thread, err := h.opts.Board.Notes.Get(ctx, note.ParentID)
	if err != nil {
		failErr(w, err)
		return
	}
	question := h.questionOfRun(ctx, run, thread)
	if h.opts.Board.Live != nil {
		h.opts.Board.Live.Remove(ctx, thread.ID)
	}
	if _, err := h.opts.Board.Notes.Restart(ctx, thread.ID, note.ID); err != nil {
		failErr(w, err)
		return
	}
	var again *model.Note
	if run.IsNote() {
		again, err = h.opts.Board.RetryNote(ctx, access.UserFrom(ctx), thread, run.UserName)
	} else {
		again, err = h.opts.Board.Retry(ctx, access.UserFrom(ctx), thread, question)
	}
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, again)
}

// deleteThreadArtifacts takes the thread's files out of the tree with it.
func (h *Handlers) deleteThreadArtifacts(r *http.Request, note *model.Note) {
	if h.opts.ArtifactStore == nil || note.ParentID != "" {
		return
	}
	_, err := h.opts.ArtifactStore.Remove(r.Context(), "threads/"+note.ID, access.UserFrom(r.Context()).Name)
	if err != nil && !errors.Is(err, artifactstore.ErrNotFound) {
		slog.Warn("thread artifacts not removed", "thread", note.ID, "err", err)
	}
}
