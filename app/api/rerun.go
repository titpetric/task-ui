package api

import (
	"context"
	"net/http"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
)

// rerunRun runs a stored run again with its inputs, as the caller.
func (h *Handlers) rerunRun(w http.ResponseWriter, r *http.Request) {
	run, err := h.runOf(r)
	if err != nil {
		failErr(w, err)
		return
	}
	// A live session knows how the run stands; the row lags behind it.
	if session, ok := h.opts.Runner.Get(run.ID); ok {
		*run = session.Snapshot()
	}
	if !run.Finished() {
		fail(w, http.StatusConflict, "you can view this run, but it hasn't ended yet")
		return
	}
	// A prompt's run repeats as the question it answered, not as a job:
	// POST /api/runs refuses the job a prompt runs under.
	if run.IsPrompt() || run.IsNote() {
		h.askAgain(w, r, run)
		return
	}
	h.start(w, r, RerunRequest(run))
}

// askAgain runs the question a prompt or a note's agent answered again in its thread, as the caller.
func (h *Handlers) askAgain(w http.ResponseWriter, r *http.Request, run *model.Run) {
	if run.IsNote() {
		if !h.require(w, r, "note/edit") {
			return
		}
	} else if !h.require(w, r, "prompt/edit") {
		return
	}
	if access.FromRun(r.Context()) {
		fail(w, http.StatusConflict, "a run's token can't start a prompt: do the work with the task tools")
		return
	}
	if h.opts.Board == nil {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	thread, err := h.opts.Board.Notes.ByRun(r.Context(), run.ID)
	if err != nil {
		fail(w, http.StatusNotFound, "the question this run answered is gone")
		return
	}
	var again *model.Note
	if run.IsNote() {
		again, err = h.opts.Board.RetryNote(r.Context(), access.UserFrom(r.Context()), thread, run.UserName)
	} else {
		question := h.questionOfRun(r.Context(), run, thread)
		again, err = h.opts.Board.Retry(r.Context(), access.UserFrom(r.Context()), thread, question)
	}
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, again)
}

// questionOfRun returns the question a run answered, the thread itself when the events name none.
func (h *Handlers) questionOfRun(ctx context.Context, run *model.Run, thread *model.Note) *model.Note {
	if h.opts.Board.NoteEvents == nil {
		return thread
	}
	events, err := h.opts.Board.NoteEvents.ListRun(ctx, run.ID)
	if err != nil {
		return thread
	}
	for _, event := range events {
		if event.QuestionID == "" {
			continue
		}
		if question, err := h.opts.Board.Notes.Get(ctx, event.QuestionID); err == nil {
			return question
		}
	}
	return thread
}

// RerunRequest returns the request that runs a stored run again: its
// folder, directory, job and arguments, the job naming its host.
func RerunRequest(run *model.Run) RunRequest {
	return RunRequest{Folder: run.Folder, Dir: run.Dir, Job: run.Job, Args: run.ArgList()}
}
