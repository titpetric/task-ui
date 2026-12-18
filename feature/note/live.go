package note

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/claudesession"
	"github.com/titpetric/task-ui/internal/memwatch"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// liveIdle is how long a session waits for the next turn before stopping.
const liveIdle = 10 * time.Minute

// localEnv returns the last value of a name in an environment list.
func localEnv(env []string, name string) string {
	value := ""
	for _, entry := range env {
		if key, found, ok := strings.Cut(entry, "="); ok && key == name {
			value = found
		}
	}
	return value
}

// liveCheck is how often the idle time of a session is read.
const liveCheck = 30 * time.Second

// LiveSessions keeps one Claude Code process per prompt thread, fed a turn at a time.
type LiveSessions struct {
	board *Board
	store *storage.LiveStorage
	// Grace is how long a stopped live process gets before SIGKILL.
	Grace time.Duration
	mu    sync.Mutex
	procs map[string]*liveProcess
	// closing says Shutdown has begun: start no process and settle no turn.
	closing atomic.Bool
}

// NewLiveSessions returns the live sessions of a store over a board.
func NewLiveSessions(store *storage.LiveStorage, board *Board) *LiveSessions {
	return &LiveSessions{board: board, store: store, procs: map[string]*liveProcess{}, Grace: 2 * time.Second}
}

// grace returns the stop grace, a default when unset.
func (l *LiveSessions) grace() time.Duration {
	if l.Grace > 0 {
		return l.Grace
	}
	return 2 * time.Second
}

// Dispatch queues a turn for a thread's session, starting the process when it is not up.
func (l *LiveSessions) Dispatch(thread, question *model.Note, req runner.Request, again *model.Note) bool {
	if l == nil || l.closing.Load() || l.store == nil || l.board == nil || thread == nil || again == nil || req.User == nil {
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

// Shutdown waits for each live turn in flight to answer, then stops the process.
func (l *LiveSessions) Shutdown(ctx context.Context) {
	if l == nil {
		return
	}
	l.closing.Store(true)
	l.mu.Lock()
	procs := make([]*liveProcess, 0, len(l.procs))
	for _, proc := range l.procs {
		procs = append(procs, proc)
	}
	l.procs = map[string]*liveProcess{}
	l.mu.Unlock()
	var wg sync.WaitGroup
	for _, proc := range procs {
		wg.Add(1)
		go func(proc *liveProcess) {
			defer wg.Done()
			proc.drain(ctx)
			proc.finish()
		}(proc)
	}
	wg.Wait()
	if len(procs) > 0 {
		slog.Info("live sessions stopped", "count", len(procs))
	}
}

// Resume starts a thread's session for the turns already queued and wakes it.
func (l *LiveSessions) Resume(thread *model.Note, req runner.Request) bool {
	if l == nil || l.closing.Load() || l.store == nil || l.board == nil || thread == nil || req.User == nil {
		return false
	}
	proc := l.process(thread.ID)
	if proc == nil {
		var err error
		proc, err = l.start(thread, req)
		if err != nil {
			slog.Warn("live session not resumed", "thread", thread.ID, "err", err)
			return false
		}
	}
	l.wake(proc)
	return true
}

// Queued returns the oldest turn of a thread that no process sent.
func (l *LiveSessions) Queued(ctx context.Context, threadID string) (*model.LiveTurn, bool) {
	if l == nil || l.store == nil {
		return nil, false
	}
	turn, err := l.store.NextQueued(ctx, threadID)
	return turn, err == nil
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

// harnessOf returns the harness a thread's session runs.
func (l *LiveSessions) harnessOf(ctx context.Context, thread *model.Note, req runner.Request) string {
	if harness := localEnv(req.Env, "TASK_UI_AGENT_HARNESS"); harness != "" {
		return harness
	}
	if agent := l.board.AnswererOf(ctx, thread); agent != "" {
		if harness := localEnv(l.board.agentEnv(ctx, agent), "TASK_UI_AGENT_HARNESS"); harness != "" {
			return harness
		}
	}
	return "claude"
}

// start builds and starts a thread's session, a persistent Claude process or a harness turn worker.
func (l *LiveSessions) start(thread *model.Note, req runner.Request) (*liveProcess, error) {
	ctx := context.Background()
	if harness := l.harnessOf(ctx, thread, req); harness != "claude" {
		return l.startHarness(thread, req, harness)
	}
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
	if agent := l.board.AnswererOf(ctx, thread); agent != "" {
		req.Env = append(req.Env, "TASK_UI_PROMPT_AGENT="+agent)
		req.Env = append(req.Env, l.board.agentEnv(ctx, agent)...)
	}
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
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setsid = true
	if err := cmd.Start(); err != nil {
		closeMCP()
		cleanup()
		return nil, err
	}
	pid := cmd.Process.Pid
	proc := &liveProcess{
		threadID: thread.ID, root: thread, userID: req.User.ID, userName: req.User.Name, session: req.ClaudeSession,
		folder: req.Folder.ID, dir: req.Job.Dir, cmd: cmd, pgid: pid, grace: l.grace(),
		stdin: stdin, cleanup: func() { closeMCP(); cleanup() },
		wake: make(chan struct{}, 1), done: make(chan struct{}), last: time.Now(), resumed: resumed,
	}
	if pgid, err := syscall.Getpgid(pid); err == nil && pgid == pid {
		proc.ownGroup = true
	} else {
		slog.Warn("live session is not its own process group", "thread", thread.ID, "err", err)
	}
	if limit := l.board.AgentMemoryLimit; limit > 0 && proc.ownGroup {
		stop, started := memwatch.Watch(memwatch.Options{
			Pgid:  pid,
			Limit: limit,
			Kill: func(rss, over uint64) {
				reason := fmt.Sprintf("The live session went over the %s memory limit (%s resident) and was stopped.",
					memwatch.FormatSize(over), memwatch.FormatSize(rss))
				slog.Warn("live session over memory limit", "thread", thread.ID, "rss", rss, "limit", over)
				go proc.stopGroup(reason)
			},
		})
		if started {
			proc.watch = stop
		}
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

// liveInput is the stream-json line a turn sends.
type liveInput struct {
	Type            string      `json:"type"`
	Message         liveMessage `json:"message"`
	ParentToolUseID any         `json:"parent_tool_use_id"`
	UUID            string      `json:"uuid"`
}

// liveMessage is the message of a turn.
type liveMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
