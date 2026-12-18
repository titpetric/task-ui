package note

import (
	"context"
	"log/slog"
	"os"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/claudesession"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// setState records a state a user reports, working letting go of a run of the board's that is over.
func (b *Board) setState(ctx context.Context, user *model.User, note *model.Note, state string) error {
	if state == model.NoteWorking && note.RunID != "" && !b.live(note.RunID) {
		if err := b.Notes.Release(ctx, note.ID, state); err != nil {
			return err
		}
		note.State, note.RunID = state, ""
		return nil
	}
	if b.byAgent(ctx, user, note) {
		state = b.reported(note.ID, state)
	} else if state == model.NoteDone || state == model.NoteFailed {
		b.resolve(note.ID)
	}
	if err := b.Notes.SetState(ctx, note.ID, state, ""); err != nil {
		return err
	}
	note.State = state
	return nil
}

// byAgent reports whether a state comes from an agent the thread names, which waits for the thread's other agents.
func (b *Board) byAgent(ctx context.Context, user *model.User, note *model.Note) bool {
	if user == nil || b.Users == nil {
		return false
	}
	for _, agent := range b.threadAgents(ctx, note) {
		if agent.Name == user.Name {
			return true
		}
	}
	return false
}

// live reports whether a run of the board's is going, or still settling.
func (b *Board) live(runID string) bool {
	if b.Runner == nil {
		return false
	}
	session, ok := b.Runner.Get(runID)
	if !ok {
		return false
	}
	select {
	case <-session.Done():
		return false
	default:
		return true
	}
}

// Recover resumes the sessions a restart cut short and starts what never ran.
func (b *Board) Recover(ctx context.Context) error {
	open, err := b.Notes.List(ctx, storage.NoteFilter{State: model.NoteOpen})
	if err != nil {
		return err
	}
	prompts, err := b.Notes.List(ctx, storage.NoteFilter{State: model.NoteOpen, Prompts: true})
	if err != nil {
		return err
	}
	working, err := b.Notes.List(ctx, storage.NoteFilter{State: model.NoteWorking})
	if err != nil {
		return err
	}
	workingPrompts, err := b.Notes.List(ctx, storage.NoteFilter{State: model.NoteWorking, Prompts: true})
	if err != nil {
		return err
	}
	keep, seen := b.liveSessions(), map[string]bool{}
	var resumes []pendingResume
	var queuedResumes []pendingResume
	var retries []pendingLive
	for _, note := range append(working, workingPrompts...) {
		if note.RunID == "" && !note.IsPrompt() {
			continue
		}
		if note.RunID != "" && b.Runner != nil {
			if _, live := b.Runner.Get(note.RunID); live {
				continue
			}
		}
		if note.IsPrompt() && b.Live != nil && b.Live.has(ctx, note.ID) {
			turn, cut := b.Live.Interrupted(ctx, note.ID)
			reason := "task-ui restarted while the turn was going."
			if b.Crashed {
				reason = "task-ui was killed while the turn was going; restart it to continue."
			}
			b.Live.Fail(ctx, note.ID, reason)
			if queued, ok := b.Live.Queued(ctx, note.ID); ok {
				if resume, ok := b.liveQueued(ctx, &note, queued); ok {
					queuedResumes = append(queuedResumes, resume)
					if !cut {
						continue
					}
				}
			}
			if b.Crashed {
				b.failCut(ctx, &note, reason, b.turnAnswer(ctx, turn, &note))
				continue
			}
			if cut {
				if retry, ok := b.retryLive(ctx, &note, turn); ok {
					b.discardAnswer(ctx, b.replyNote(ctx, turn.AnswerID))
					retries = append(retries, retry)
					continue
				}
			}
			b.dropAnswers(ctx, &note)
			b.finishEach(ctx, &note, model.NoteFailed, reason, nil)
			continue
		}
		if note.IsPrompt() {
			if b.Crashed {
				b.keepSession(ctx, &note, keep)
				b.failCut(ctx, &note, "task-ui was killed while the prompt was going; restart it to continue.", b.working(ctx, &note))
				continue
			}
			if resume, ok := b.resumePrompt(ctx, &note, seen, keep); ok {
				resumes = append(resumes, resume)
				continue
			}
		}
		message := "task-ui restarted while the run was going."
		if b.Crashed {
			message = "task-ui was killed while the run was going."
		}
		b.finishEach(ctx, &note, model.NoteFailed, message, b.working(ctx, &note))
	}
	// Before any run starts: a directory a re-asked prompt is about to make is not an orphan.
	b.cleanSessions(keep)
	if !b.Crashed {
		for _, resume := range resumes {
			b.dispatchPrompt(resume.note, nil, resume.req, nil)
		}
		for _, retry := range retries {
			b.dispatchPrompt(retry.thread, retry.question, retry.req, nil)
		}
		for i := range open {
			if open[i].RunID != "" {
				continue
			}
			b.dispatchFor(&open[i], b.threadAgents(ctx, &open[i]), nil)
		}
	}
	// A turn a restart left queued never started: it goes after a crash too.
	for _, queued := range queuedResumes {
		b.Live.Resume(queued.note, queued.req)
	}
	for i := range prompts {
		if prompts[i].RunID != "" {
			continue
		}
		b.dropAnswers(ctx, &prompts[i])
		if b.Crashed {
			b.finishEach(ctx, &prompts[i], model.NoteFailed, "task-ui was killed before this prompt ran; ask again.", nil)
			continue
		}
		b.reask(ctx, &prompts[i])
	}
	return nil
}

// turnAnswer returns the reply a cut turn was writing, else the thread's working reply.
func (b *Board) turnAnswer(ctx context.Context, turn *model.LiveTurn, thread *model.Note) *model.Note {
	if turn != nil {
		if reply := b.replyNote(ctx, turn.AnswerID); reply != nil {
			return reply
		}
	}
	return b.working(ctx, thread)
}

// failCut marks a cut run's reply failed, keeping the run id the rerun control reads.
func (b *Board) failCut(ctx context.Context, note *model.Note, body string, reply *model.Note) {
	if reply != nil && body != "" {
		runID := reply.RunID
		if runID == "" {
			runID = note.RunID
		}
		if err := b.Notes.Answer(ctx, reply.ID, body, model.NoteFailed, runID); err != nil {
			slog.Warn("cut answer not failed", "note", reply.ID, "err", err)
		}
	}
	b.settle(ctx, note, model.NoteFailed)
}

// keepSession keeps a cut prompt's Claude session on disk for a manual restart.
func (b *Board) keepSession(ctx context.Context, note *model.Note, keep map[string]bool) {
	if b.Runs == nil || note.RunID == "" {
		return
	}
	if old, err := b.Runs.Get(ctx, note.RunID); err == nil && old.ClaudeSession != "" {
		keep[old.ClaudeSession] = true
	}
}

// dropAnswers removes the empty replies a crash left before a prompt started.
func (b *Board) dropAnswers(ctx context.Context, thread *model.Note) {
	replies, err := b.Notes.Replies(ctx, []string{thread.ID})
	if err != nil {
		return
	}
	for i := range replies[thread.ID] {
		b.discardAnswer(ctx, &replies[thread.ID][i])
	}
}

// pendingResume is a working prompt and the request that continues its session.
type pendingResume struct {
	note *model.Note
	req  runner.Request
}

// pendingLive is the question a restart cut short, and the request that asks it again.
type pendingLive struct {
	thread   *model.Note
	question *model.Note
	req      runner.Request
}

// retryLive prepares the turn a restart cut short to run again, and answers whether it can.
func (b *Board) retryLive(ctx context.Context, thread *model.Note, turn *model.LiveTurn) (pendingLive, bool) {
	if turn == nil || turn.QuestionID == "" || b.Users == nil {
		return pendingLive{}, false
	}
	question, err := b.Notes.Get(ctx, turn.QuestionID)
	if err != nil {
		return pendingLive{}, false
	}
	user, err := b.Users.Get(ctx, turn.UserID)
	if err != nil {
		return pendingLive{}, false
	}
	req, err := b.promptRequest(ctx, user, thread.Dir)
	if err != nil {
		return pendingLive{}, false
	}
	return pendingLive{thread: thread, question: question, req: req}, true
}

// liveQueued prepares the turns a restart left queued to start, and answers whether they can.
func (b *Board) liveQueued(ctx context.Context, thread *model.Note, turn *model.LiveTurn) (pendingResume, bool) {
	if turn == nil || b.Users == nil {
		return pendingResume{}, false
	}
	user, err := b.Users.Get(ctx, turn.UserID)
	if err != nil {
		return pendingResume{}, false
	}
	req, err := b.promptRequest(ctx, user, thread.Dir)
	if err != nil {
		return pendingResume{}, false
	}
	return pendingResume{note: thread, req: req}, true
}

// replyNote returns a reply by ID, nil for one that is gone.
func (b *Board) replyNote(ctx context.Context, id string) *model.Note {
	if id == "" || b.Notes == nil {
		return nil
	}
	reply, err := b.Notes.Get(ctx, id)
	if err != nil {
		return nil
	}
	return reply
}

// resumePrompt prepares a working prompt's Claude session to continue, and answers whether it can.
func (b *Board) resumePrompt(ctx context.Context, note *model.Note, seen, keep map[string]bool) (pendingResume, bool) {
	if note.RunID == "" || seen[note.RunID] || b.Runs == nil || b.Runner == nil || b.Users == nil || b.ClaudeDir == "" {
		return pendingResume{}, false
	}
	old, err := b.Runs.Get(ctx, note.RunID)
	if err != nil || old.ClaudeSession == "" {
		return pendingResume{}, false
	}
	if _, err := os.Stat(claudesession.Dir(b.ClaudeDir, old.UserName, old.ClaudeSession)); err != nil {
		return pendingResume{}, false
	}
	user, err := b.Users.Get(ctx, note.UserID)
	if err != nil {
		return pendingResume{}, false
	}
	req, err := b.promptRequest(ctx, user, note.Dir)
	if err != nil {
		return pendingResume{}, false
	}
	req.ClaudeSession, req.Resume = old.ClaudeSession, true
	seen[note.RunID] = true
	keep[old.ClaudeSession] = true
	return pendingResume{note: note, req: req}, true
}

// liveSessions returns the Claude sessions the runner holds, for the cleanup to keep.
func (b *Board) liveSessions() map[string]bool {
	keep := map[string]bool{}
	if b.Runner == nil {
		return keep
	}
	for _, session := range b.Runner.List() {
		if session.Run.ClaudeSession != "" {
			keep[session.Run.ClaudeSession] = true
		}
	}
	if b.Live != nil {
		for _, id := range b.Live.SessionIDs(context.Background()) {
			keep[id] = true
		}
	}
	return keep
}

// stopped reports a shutdown's kill, which leaves the session for Recover, else removes the run's session.
func (b *Board) stopped(req runner.Request) bool {
	if b.closing.Load() && localEnv(req.Env, "TASK_UI_LIVE_TURN") == "" {
		return true
	}
	harness := localEnv(req.Env, "TASK_UI_AGENT_HARNESS")
	if b.ClaudeDir != "" && req.User != nil && (harness == "" || harness == "claude") {
		_ = claudesession.Remove(claudesession.Dir(b.ClaudeDir, req.User.Name, req.ClaudeSession))
	}
	return false
}

// Close stops the board settling the runs a shutdown kills.
func (b *Board) Close() { b.closing.Store(true) }

// cleanSessions removes the session directories no live or resumed run names.
func (b *Board) cleanSessions(keep map[string]bool) {
	if b.ClaudeDir == "" {
		return
	}
	if err := claudesession.Clean(b.ClaudeDir, keep); err != nil {
		slog.Warn("claude sessions not cleaned", "err", err)
	}
}
