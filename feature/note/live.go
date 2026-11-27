package note

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/claudesession"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// liveIdle is how long a session waits for the next turn before stopping.
const liveIdle = 10 * time.Minute

// liveCheck is how often the idle time of a session is read.
const liveCheck = 30 * time.Second

// LiveSessions keeps one Claude Code process per prompt thread, fed a turn at a time.
type LiveSessions struct {
	board *Board
	store *storage.LiveStorage
	mu    sync.Mutex
	procs map[string]*liveProcess
}

// NewLiveSessions returns the live sessions of a store over a board.
func NewLiveSessions(store *storage.LiveStorage, board *Board) *LiveSessions {
	return &LiveSessions{board: board, store: store, procs: map[string]*liveProcess{}}
}

// Dispatch queues a turn for a thread's session, starting the process when it is not up.
func (l *LiveSessions) Dispatch(thread, question *model.Note, req runner.Request, again *model.Note) bool {
	if l == nil || l.store == nil || l.board == nil || thread == nil || again == nil || req.User == nil {
		return false
	}
	proc := l.process(thread.ID)
	if proc == nil {
		var err error
		proc, err = l.start(thread, req)
		if err != nil {
			slog.Warn("live session not started", "thread", thread.ID, "err", err)
			return false
		}
	}
	turn := &model.LiveTurn{ThreadID: thread.ID, QuestionID: question.ID, AnswerID: again.ID, UserID: req.User.ID, UserName: req.User.Name}
	if err := l.store.Enqueue(context.Background(), turn); err != nil {
		slog.Warn("live turn not queued", "thread", thread.ID, "err", err)
		return false
	}
	l.board.dispatching(thread.ID, 1)
	if err := l.board.Notes.SetState(context.Background(), thread.ID, model.NoteWorking, again.RunID); err != nil {
		slog.Warn("note state not saved", "note", thread.ID, "err", err)
	}
	thread.State, thread.RunID = model.NoteWorking, again.RunID
	l.board.publish(thread)
	l.wake(proc)
	return true
}

// Stop ends a thread's process, keeping the Claude session to resume.
func (l *LiveSessions) Stop(threadID string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	proc := l.procs[threadID]
	delete(l.procs, threadID)
	l.mu.Unlock()
	if proc != nil {
		proc.shutdown()
	}
	if l.store != nil {
		_ = l.store.Stopped(context.Background(), threadID)
		_ = l.store.Idle(context.Background(), threadID)
	}
}

// Remove stops a thread's session and forgets it, with its Claude session directory.
func (l *LiveSessions) Remove(ctx context.Context, threadID string) {
	if l == nil || l.store == nil {
		return
	}
	live, _ := l.store.Session(ctx, threadID)
	l.Stop(threadID)
	_ = l.store.DeleteTurns(ctx, threadID)
	_ = l.store.Delete(ctx, threadID)
	if live != nil && l.board.ClaudeDir != "" {
		_ = claudesession.Remove(claudesession.Dir(l.board.ClaudeDir, live.UserName, live.ClaudeSession))
	}
}

// SessionIDs returns the Claude sessions the live threads hold, for the startup cleanup.
func (l *LiveSessions) SessionIDs(ctx context.Context) []string {
	if l == nil || l.store == nil {
		return nil
	}
	ids, err := l.store.SessionIDs(ctx)
	if err != nil {
		return nil
	}
	return ids
}

// Fail answers the turns a restart cut short, and marks the session idle.
func (l *LiveSessions) Fail(ctx context.Context, threadID, reason string) {
	if l == nil || l.store == nil {
		return
	}
	_ = l.store.FailSent(ctx, threadID, reason)
	_ = l.store.Idle(ctx, threadID)
}

// Interrupted returns the last turn a restart cut short, if one was sent.
func (l *LiveSessions) Interrupted(ctx context.Context, threadID string) (*model.LiveTurn, bool) {
	if l == nil || l.store == nil {
		return nil, false
	}
	turns, err := l.store.Turns(ctx, threadID)
	if err != nil {
		return nil, false
	}
	for i := len(turns) - 1; i >= 0; i-- {
		if turns[i].State == "sent" {
			return &turns[i], true
		}
	}
	return nil, false
}

// has reports whether a thread has a live session, idle or active.
func (l *LiveSessions) has(ctx context.Context, threadID string) bool {
	if l == nil || l.store == nil {
		return false
	}
	_, err := l.store.Session(ctx, threadID)
	return err == nil
}

// process returns a thread's running process, nil for none.
func (l *LiveSessions) process(threadID string) *liveProcess {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.procs[threadID]
}

// forget removes a process that ended on its own.
func (l *LiveSessions) forget(proc *liveProcess) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.procs[proc.threadID] == proc {
		delete(l.procs, proc.threadID)
	}
}

// wake tells a process the queue has a turn.
func (l *LiveSessions) wake(proc *liveProcess) {
	select {
	case proc.wake <- struct{}{}:
	default:
	}
}

// start builds and starts a thread's Claude process with a session of its own.
func (l *LiveSessions) start(thread *model.Note, req runner.Request) (*liveProcess, error) {
	ctx := context.Background()
	live, err := l.store.Session(ctx, thread.ID)
	resumed := err == nil
	if resumed && live.ClaudeSession != "" {
		req.ClaudeSession = live.ClaudeSession
	}
	if req.ClaudeSession == "" {
		req.ClaudeSession = model.NewID()
	}
	req.ID = model.NewID()
	job := *req.Job
	job = *l.board.agentCommand(&job, "live")
	req.Job = &job
	req.NoPull = resumed
	req.Resume = resumed
	req.Env = append(append([]string{}, req.Env...),
		"TASK_UI_LIVE_DIR="+req.Dir,
		"TASK_UI_LIVE_THREAD="+thread.ID,
	)
	req.Env = append(req.Env, instructions(thread, thread.Body)...)
	req.Env = append(req.Env, l.board.hosts(ctx)...)
	mcp, closeMCP := l.board.mcpEnv(req.User, thread.ID)
	req.Env = append(req.Env, mcp...)
	cmd, cleanup, err := l.board.Runner.Prepare(ctx, req)
	if err != nil {
		closeMCP()
		return nil, err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		closeMCP()
		cleanup()
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		closeMCP()
		cleanup()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		closeMCP()
		cleanup()
		return nil, err
	}
	proc := &liveProcess{
		threadID: thread.ID, root: thread, userID: req.User.ID, userName: req.User.Name, session: req.ClaudeSession,
		folder: req.Folder.ID, dir: req.Job.Dir, cmd: cmd,
		stdin: stdin, cleanup: func() { closeMCP(); cleanup() },
		wake: make(chan struct{}, 1), done: make(chan struct{}), last: time.Now(), resumed: resumed,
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
	go l.send(proc)
	go l.read(stdout, proc)
	go l.tick(proc)
	return proc, nil
}

// tick stops a session that has waited for a turn too long.
func (l *LiveSessions) tick(proc *liveProcess) {
	ticker := time.NewTicker(liveCheck)
	defer ticker.Stop()
	for {
		select {
		case <-proc.done:
			return
		case <-ticker.C:
			proc.mu.Lock()
			idle := proc.current == nil && time.Since(proc.last) > liveIdle
			proc.mu.Unlock()
			if idle {
				l.idle(proc)
				return
			}
		}
	}
}

// idle stops a waiting process and marks the thread's session idle.
func (l *LiveSessions) idle(proc *liveProcess) {
	proc.mu.Lock()
	if proc.current != nil {
		proc.mu.Unlock()
		return
	}
	proc.mu.Unlock()
	l.mu.Lock()
	if l.procs[proc.threadID] == proc {
		delete(l.procs, proc.threadID)
	}
	l.mu.Unlock()
	_ = l.store.Stopped(context.Background(), proc.threadID)
	_ = l.store.Idle(context.Background(), proc.threadID)
	proc.shutdown()
}
