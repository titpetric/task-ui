package note

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/runner"
)

// startHarness starts a worker that runs a thread's queued turns with a named harness session.
func (l *LiveSessions) startHarness(thread *model.Note, req runner.Request, harness string) (*liveProcess, error) {
	ctx := context.Background()
	live, err := l.store.Session(ctx, thread.ID)
	resumed := err == nil
	if resumed && live.ClaudeSession != "" {
		req.ClaudeSession = live.ClaudeSession
	}
	if req.ClaudeSession == "" {
		req.ClaudeSession = model.NewID()
	}
	runCtx, cancel := context.WithCancel(context.Background())
	proc := &liveProcess{
		threadID: thread.ID, root: thread, userID: req.User.ID, userName: req.User.Name, session: req.ClaudeSession,
		folder: req.Folder.ID, dir: req.Job.Dir, harness: true, harnessName: harness,
		ctx: runCtx, request: cloneRequest(req), stopCh: make(chan struct{}), cancel: cancel,
		wake: make(chan struct{}, 1), done: make(chan struct{}), grace: l.grace(),
		last: time.Now(), resumed: resumed,
	}
	if err := l.store.Put(ctx, &model.LiveSession{
		ThreadID: thread.ID, UserID: req.User.ID, UserName: req.User.Name,
		ClaudeSession: req.ClaudeSession, Dir: req.Dir, WorkspaceID: thread.WorkspaceID, State: "active",
	}); err != nil {
		slog.Warn("live session not saved", "thread", thread.ID, "err", err)
	}
	l.mu.Lock()
	l.procs[thread.ID] = proc
	l.mu.Unlock()
	go l.serveHarness(proc)
	return proc, nil
}

// cloneRequest copies a request with its environment slice ready to append.
func cloneRequest(req runner.Request) runner.Request {
	req.Env = append([]string{}, req.Env...)
	return req
}

// serveHarness runs queued turns of one thread one at a time on its named harness session.
func (l *LiveSessions) serveHarness(proc *liveProcess) {
	defer close(proc.done)
	defer l.forget(proc)
	ticker := time.NewTicker(liveCheck)
	defer ticker.Stop()
	for {
		if l.closing.Load() {
			return
		}
		select {
		case <-proc.stopCh:
			return
		case <-proc.wake:
		case <-ticker.C:
			proc.mu.Lock()
			idle := proc.current == nil && time.Since(proc.last) > liveIdle
			proc.mu.Unlock()
			if idle {
				l.idle(proc)
				return
			}
			continue
		}
		for {
			if l.closing.Load() {
				return
			}
			select {
			case <-proc.stopCh:
				return
			default:
			}
			turn, err := l.store.NextQueued(context.Background(), proc.threadID)
			if err != nil {
				break
			}
			l.serveHarnessTurn(proc, turn)
		}
	}
}

// serveHarnessTurn runs one queued turn on a one-shot harness process and records its result.
func (l *LiveSessions) serveHarnessTurn(proc *liveProcess, turn *model.LiveTurn) {
	ctx := context.Background()
	answer, err := l.board.Notes.Get(ctx, turn.AnswerID)
	if err != nil {
		_ = l.store.Failed(ctx, turn.ID, "the reply is not there")
		return
	}
	question, err := l.board.Notes.Get(ctx, turn.QuestionID)
	if err != nil {
		_ = l.store.Failed(ctx, turn.ID, "the question is not there")
		return
	}
	_ = l.store.Turn(ctx, turn.ID)
	_ = l.store.Touch(ctx, proc.threadID)
	proc.mu.Lock()
	proc.current, proc.answer, proc.runID = turn, answer, answer.RunID
	proc.last = time.Now()
	session, resumed := proc.session, proc.resumed
	proc.mu.Unlock()
	defer func() {
		proc.mu.Lock()
		proc.current, proc.answer, proc.runID = nil, nil, ""
		proc.last = time.Now()
		proc.mu.Unlock()
	}()

	req := cloneRequest(proc.request)
	req.ClaudeSession = session
	req.Resume = resumed
	req.Env = append(req.Env, "TASK_UI_LIVE_THREAD="+proc.threadID, "TASK_UI_LIVE_TURN=1")
	sessionPath := ""
	if file, err := os.CreateTemp("", "task-ui-harness-session-*"); err == nil {
		sessionPath = file.Name()
		_ = file.Close()
		_ = os.Remove(sessionPath)
		defer os.Remove(sessionPath)
		req.Env = append(req.Env, "TASK_UI_HARNESS_SESSION_FILE="+sessionPath)
	}
	req, reply, cleanup, ok := l.board.promptEnv(proc.root, question, req, answer)
	if !ok {
		_ = l.store.Failed(ctx, turn.ID, "the turn did not start")
		return
	}
	defer cleanup()
	l.board.run(proc.ctx, proc.root, question, req, reply, "The prompt", answer)
	l.finishHarnessTurn(proc, turn, answer, sessionPath)
}

// finishHarnessTurn records a turn's outcome and captures a harness-assigned session ID.
func (l *LiveSessions) finishHarnessTurn(proc *liveProcess, turn *model.LiveTurn, answer *model.Note, sessionPath string) {
	ctx := context.Background()
	state, body := answer.State, answer.Body
	if fresh, err := l.board.Notes.Get(ctx, answer.ID); err == nil {
		state, body = fresh.State, fresh.Body
	}
	switch state {
	case model.NoteDone:
		_ = l.store.Answered(ctx, turn.ID, "", "")
	case model.NoteFailed:
		_ = l.store.Failed(ctx, turn.ID, body)
	default:
		_ = l.store.Failed(ctx, turn.ID, "the turn ended without a reply")
	}
	captured := ""
	if sessionPath != "" {
		if data, err := os.ReadFile(sessionPath); err == nil {
			captured = strings.TrimSpace(string(data))
		}
	}
	proc.mu.Lock()
	old := proc.session
	if captured != "" {
		proc.session = captured
	}
	proc.resumed = proc.resumed || captured != "" || (proc.harnessName != "opencode" && state == model.NoteDone)
	proc.mu.Unlock()
	if captured != "" && captured != old {
		if live, err := l.store.Session(ctx, proc.threadID); err == nil {
			live.ClaudeSession = captured
			if err := l.store.Put(ctx, live); err != nil {
				slog.Warn("live session not updated", "thread", proc.threadID, "err", err)
			}
		}
	}
}
