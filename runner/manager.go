// Package runner runs jobs and keeps them running: a session per run,
// detached from any window, with a terminal emulator behind it that
// holds the screen at every moment, windows that attach and detach, a
// lock that allows one run per job across the instance, and the
// artifacts a run leaves behind. As many runs do work at once as the
// machine has CPUs, the rest wait in line. A prompt's runs and the Notes
// agent's are each a Claude session of their own and go side by side.
package runner

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/event"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/internal/memwatch"
)

// The errors a start or an attach can end in.
var (
	// ErrBusy reports a job that is already running.
	ErrBusy = errors.New("already running")
	// ErrNotRunning refuses input to a run that is not running.
	ErrNotRunning = errors.New("the run has already ended")
	// ErrNotInteractive refuses input to a job that takes none.
	ErrNotInteractive = errors.New("the job takes no input")
	// ErrNotFound reports a session that does not exist.
	ErrNotFound = errors.New("no such run")
	// ErrMoving refuses a run of a folder whose project is moving, and a
	// second move of it.
	ErrMoving = errors.New("the project is moving")
	// ErrNoArgs refuses arguments for a job that takes none.
	ErrNoArgs = errors.New("the job takes no arguments")
	// ErrQueueFull refuses a run that would wait behind MaxQueued runs of
	// its job.
	ErrQueueFull = fmt.Errorf("%d runs of the job wait already; start it again once one of them started", MaxQueued)
	// ErrNoWorkspace refuses a run of a folder in no workspace.
	ErrNoWorkspace = errors.New("the folder is in no workspace: pick a workspace to run in")
)

// MaxQueued is how many runs of a job wait at most for the run going.
const MaxQueued = 10

// Manager starts runs and holds their sessions.
type Manager struct {
	opts Options
	// Events gets the runs topic told of each run as it starts and as
	// it ends: a `run` event with the run row. Nil tells nobody.
	Events *event.Bus

	mu       sync.Mutex
	sessions map[string]*Session
	byKey    map[string]*Session
	// queued are the sessions that wait for the session of their key, in
	// the order they came; closing starts none of them any more.
	queued  map[string][]*Session
	closing bool
	// pulls holds one lock per checkout, so its runs pull one at a time.
	pulls map[string]*sync.Mutex
	// frozen are the folders that are moving: no run of them or of a
	// folder inside them starts.
	frozen map[string]bool
	// slots hold the runs that do work, as many at once as the machine
	// has CPUs; a run over that waits, queued, holding its job's lock.
	slots *Slots
	// runTokens are the live runs by the hash of their token, the one
	// task-ui get-secret signs in with.
	runTokens map[string]*Session
}

// New returns a manager. Zero durations get defaults.
func New(opts Options) *Manager {
	if opts.Grace <= 0 {
		opts.Grace = 5 * time.Second
	}
	if opts.KillTimeout <= 0 {
		opts.KillTimeout = 15 * time.Second
	}
	if opts.Keep <= 0 {
		opts.Keep = time.Hour
	}
	return &Manager{opts: opts, sessions: map[string]*Session{}, byKey: map[string]*Session{}, queued: map[string][]*Session{}, runTokens: map[string]*Session{}, slots: NewSlots(runtime.NumCPU())}
}

// Get returns a session by run id.
func (m *Manager) Get(id string) (*Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session, ok := m.sessions[id]
	return session, ok
}

// Position is where a run stands in the line for a slot, 0 off it.
func (m *Manager) Position(id string) int {
	return m.slots.Position(id)
}

// Active returns the session running a job, by key.
func (m *Manager) Active(key string) (*Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session, ok := m.byKey[key]
	return session, ok
}

// List returns the sessions running, oldest first.
func (m *Manager) List() []*Session {
	m.mu.Lock()
	result := make([]*Session, 0, len(m.byKey))
	for _, session := range m.byKey {
		result = append(result, session)
	}
	m.mu.Unlock()
	sort.Slice(result, func(i, j int) bool { return result[i].Run.ID < result[j].Run.ID })
	return result
}

// Start starts a run. When the job is running already it returns the
// session in the way and ErrBusy, nil for a run whose start is still
// under way, unless the request forces: then Start
// kills the run in the way, waits for it, and the new run takes its
// place; or unless the request queues: then the new run waits, queued,
// and starts once the runs before it ended. A run that does work while
// runs fill every slot waits, queued, for one, unless the line holds
// the backlog already: then Start answers ErrBacklogFull.
func (m *Manager) Start(ctx context.Context, req Request) (*Session, error) {
	if req.Folder == nil || req.Job == nil {
		return nil, errors.New("a run needs a folder and a job")
	}
	if len(req.Args) > 0 && !req.Job.TakesArgs {
		return nil, ErrNoArgs
	}
	outOfHours, err := m.gate(req)
	if err != nil {
		return nil, err
	}
	if TakesSlot(req.Job) && !m.slots.Room(m.opts.Backlog.Length(ctx)) {
		return nil, backlogFull(m.slots.Waiting())
	}
	run := req.NewRun()
	run.WorkspaceID = m.WorkspaceID(ctx, req)
	if run.WorkspaceID == "" && !req.NoWorkspace {
		return nil, ErrNoWorkspace
	}
	if run.Parallel() && run.ID == "" {
		// The run's own lock takes its ID.
		run.ID = model.NewID()
	}
	if outOfHours {
		run.Reason = strings.TrimSpace(req.Reason)
	}
	if current, err := m.acquire(run.LockKey(), run.Folder, req.Force); err != nil {
		if req.Queue && req.ID == "" && errors.Is(err, ErrBusy) {
			return m.enqueue(ctx, req, run)
		}
		return current, err
	}
	if current, err := m.replace(ctx, run); err != nil {
		m.release(run.LockKey())
		return current, err
	}
	slot := TakesSlot(req.Job)
	if slot && m.slots.Full() {
		run.State = model.StateQueued
	}
	if err := m.opts.Runs.Create(ctx, run); err != nil {
		m.release(run.LockKey())
		return nil, err
	}
	session := m.newSession(ctx, req, run)
	session.slot = slot
	if run.State == model.StateQueued {
		session.status = Status{State: model.StateQueued}
	}
	m.mu.Lock()
	m.sessions[run.ID] = session
	m.byKey[run.LockKey()] = session
	m.mu.Unlock()
	m.admit(session)
	return session, nil
}

// newSession is the session of a run a request starts, with what the
// run needs of the request.
func (m *Manager) newSession(ctx context.Context, req Request, run *model.Run) *Session {
	session := NewSession(run, req.Folder, req.Job)
	session.env = req.Env
	session.dir, session.args, session.timeout = req.Dir, req.Args, req.Timeout
	session.resume = req.Resume
	session.transcript = req.Transcript
	session.Titled = m.publish
	session.noWorkspace = req.NoWorkspace
	if session.noWorkspace {
		session.workspaceName, session.workspace, session.workspaceID, session.home = "", "", "", ""
	} else {
		session.workspaceName, session.workspace = m.workspace(ctx, req)
		session.workspaceID = m.workspaceID(ctx, session.workspaceName)
		session.home = m.home(ctx, session.workspaceName)
	}
	if req.User != nil {
		session.role = req.User.EffectiveRole()
		if m.opts.Users != nil {
			session.permissions = m.opts.Users.Permissions(ctx, req.User).Summary()
		}
	}
	return session
}

// RunsTopic is the topic the manager publishes every run on.
const RunsTopic = "runs"

// publish tells the runs topic how a run stands, when there is a bus.
func (m *Manager) publish(run model.Run) {
	if m.Events != nil {
		m.Events.Publish(RunsTopic, "run", run)
	}
}

// Stop ends a run as stopped; a queued run leaves the queue, stopped.
func (m *Manager) Stop(id string) error {
	session, ok := m.Get(id)
	if !ok {
		return ErrNotFound
	}
	if m.dequeue(session, Status{State: model.StateStopped}) {
		return nil
	}
	session.Stop(m.opts.Grace)
	return nil
}

// Kill ends a run as killed; a queued run leaves the queue, killed.
func (m *Manager) Kill(id string) error {
	session, ok := m.Get(id)
	if !ok {
		return ErrNotFound
	}
	if m.dequeue(session, Status{State: model.StateKilled}) {
		return nil
	}
	session.Kill(m.opts.Grace)
	return nil
}

// Shutdown ends the queued runs as failed, kills every run and waits
// for the sessions to settle.
func (m *Manager) Shutdown(ctx context.Context) {
	m.mu.Lock()
	m.closing = true
	var waiting []*Session
	for _, queue := range m.queued {
		waiting = append(waiting, queue...)
	}
	var slotless []*Session
	for _, id := range m.slots.Clear() {
		if session, ok := m.sessions[id]; ok {
			slotless = append(slotless, session)
		}
	}
	m.mu.Unlock()
	lost := Status{State: model.StateFailed, ExitCode: 1, Message: model.QueuedLost}
	for _, session := range waiting {
		m.dequeue(session, lost)
	}
	for _, session := range slotless {
		m.handOff(session.Key(), session)
		m.end(session, lost)
	}
	for _, session := range m.List() {
		session.Kill(m.opts.Grace)
	}
	for _, session := range m.List() {
		select {
		case <-session.Done():
		case <-ctx.Done():
			return
		}
	}
}

// serve runs a session from start to finish: the recording, the pull, the
// process, the pump, the outcome, the artifacts.
func (m *Manager) serve(session *Session) {
	ctx := context.Background()
	run := session.Run

	rec, err := m.opts.Recordings.Open(run)
	if err == nil {
		session.addSink(rec)
		session.mu.Lock()
		run.CastPath = m.opts.Recordings.Relative(rec.Path())
		copied := *run
		session.mu.Unlock()
		_ = m.opts.Runs.Update(ctx, &copied)
	} else {
		slog.Warn("recording disabled for run", "run", run.ID, "err", err)
	}

	status := m.execute(ctx, session)
	if rec != nil {
		_ = rec.Close()
	}
	// The lock goes before the windows hear the outcome, so a window
	// that runs again on the status finds the job free, or to the run
	// that waits next.
	m.handOff(run.LockKey(), session)
	m.freeSlot(session)
	m.settle(ctx, session, status)
	go m.forget(session)
}

// settle writes the outcome down and tells the windows.
func (m *Manager) settle(ctx context.Context, session *Session, status Status) {
	// The session takes the outcome before the row does: a reader that
	// sees the row ended and then reads the session, as the API does while
	// the manager keeps the session, must not find it still running.
	session.mu.Lock()
	session.Run.State, session.Run.ExitCode = status.State, int64(status.ExitCode)
	session.mu.Unlock()
	run := session.Snapshot()
	if err := m.opts.Runs.Finish(ctx, &run); err != nil {
		slog.Warn("run outcome not recorded", "run", run.ID, "err", err)
	}
	session.mu.Lock()
	session.Run.FinishedAt = run.FinishedAt
	session.mu.Unlock()
	m.collectArtifacts(ctx, session)
	slog.Info("run finished", "folder", run.Folder, "job", run.Job, "user", run.UserName, "state", status.State, "exit", status.ExitCode)
	m.publish(run)
	session.finish(status)
}

// execute does the run: a pull when the folder is in a checkout, the
// keys the policies grant the run's user in an agent, then the process,
// pumped until it exits.
func (m *Manager) execute(ctx context.Context, session *Session) Status {
	job, run := session.Job, session.Run
	if len(job.Command) == 0 && !job.IsScript() {
		return failed(session, "the job has no command")
	}
	if !session.noWorkspace {
		if err := m.pull(ctx, session); err != nil {
			return failed(session, err.Error())
		}
	}
	keys, err := m.agent(ctx, session)
	if err != nil {
		return failed(session, err.Error())
	}
	defer keys.Close()
	cmd, err := m.command(ctx, session)
	if err != nil {
		return failed(session, err.Error())
	}
	// The run's agent or none: never the server's own SSH_AUTH_SOCK.
	socket := ""
	if keys != nil {
		socket = keys.Socket
	}
	cmd.Env = append(cmd.Env, "SSH_AUTH_SOCK="+socket)
	env, revoke, err := m.runToken(session)
	if err != nil {
		return failed(session, err.Error())
	}
	defer revoke()
	cmd.Env = append(cmd.Env, env...)
	proc, err := StartProcess(cmd, int(run.TermCols), int(run.TermRows))
	if err != nil {
		return failed(session, "cannot start: "+err.Error())
	}
	session.setProcess(proc, m.opts.Grace)
	if session.timeout > 0 {
		limit := time.AfterFunc(session.timeout, func() {
			fmt.Fprintf(session, "\r\n\x1b[31mthe run went past %s\x1b[0m\r\n", session.timeout)
			session.Kill(m.opts.Grace)
		})
		defer limit.Stop()
	}
	stopWatch := m.watchMemory(session, proc, run)
	pump(proc, session)
	if stopWatch != nil {
		stopWatch()
	}
	return session.outcome(proc.Wait())
}

// watchMemory caps a Claude run's process group; ordinary jobs and @claude are not capped.
func (m *Manager) watchMemory(session *Session, proc *Process, run *model.Run) func() {
	if m.opts.AgentMemoryLimit <= 0 || !(run.IsPrompt() || run.IsNote()) {
		return nil
	}
	stop, started := memwatch.Watch(memwatch.Options{
		Pgid:  proc.PID(),
		Limit: m.opts.AgentMemoryLimit,
		Kill: func(rss, limit uint64) {
			msg := fmt.Sprintf("Claude went over the %s memory limit (%s resident); killed",
				memwatch.FormatSize(limit), memwatch.FormatSize(rss))
			slog.Warn("claude over memory limit", "run", run.ID, "rss", rss, "limit", limit)
			session.KillForMemory(msg, m.opts.Grace)
		},
	})
	if !started {
		return nil
	}
	return stop
}

// workspace returns the folder and the directory of the request's
// workspace: the one it names, or the workspace of the first segment
// of WorkspaceOf, else of the folder, under the root, or the default
// workspace, _ at the root, for a folder in no named one. Empty with no
// workspace known: without a default workspace a run at the root gets
// no workspace, no TASK_UI_WORKSPACE and the server's HOME.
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
	of := req.Folder.ID
	if req.WorkspaceOf != "" {
		of = req.WorkspaceOf
	}
	if m.opts.Workspaces == nil {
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

// WorkspaceID returns the ID of the workspace row a run of req takes, as Start finds it, "" for none or internal.
func (m *Manager) WorkspaceID(ctx context.Context, req Request) string {
	name, _ := m.workspace(ctx, req)
	return m.workspaceID(ctx, name)
}

// home returns the home of a workspace, by its folder, the HOME of its
// runs: "" with no workspace known.
func (m *Manager) home(ctx context.Context, name string) string {
	if name == "" || m.opts.Workspaces == nil {
		return ""
	}
	return folder.HomeDir(m.opts.Root, name)
}

// dirOf returns the directory of a folder ID, as the layout places it
// among the named workspaces.
func (m *Manager) dirOf(ctx context.Context, id string) string {
	var named []string
	if m.opts.Workspaces != nil {
		named, _ = m.opts.Workspaces.Folders(ctx)
	}
	return folder.Dir(m.opts.Root, folder.ScanWorkspaces(m.opts.Root, named), id)
}

// workspaceID returns the ID of the workspace row of a folder, "" for
// none or with no workspaces known.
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

func (m *Manager) artifactDir(run *model.Run) string {
	if m.opts.ArtifactRoot == "" {
		return ""
	}
	return filepath.Join(m.opts.ArtifactRoot, run.ID)
}

// parentEnv returns the server's variables a run starts with, under the
// mode in effect.
func (m *Manager) parentEnv(ctx context.Context) []string {
	if m.opts.Environment == nil {
		return inherited(m.opts.Environment.environ())
	}
	return m.opts.Environment.Env(ctx)
}

// ParentEnv returns the parent environment mode in effect.
func (m *Manager) ParentEnv(ctx context.Context) string {
	return m.opts.Environment.Mode(ctx)
}

// SetParentEnv stores the parent environment mode for the next run.
func (m *Manager) SetParentEnv(ctx context.Context, mode string) error {
	return m.opts.Environment.Set(ctx, mode)
}

// EnvNames lists the server's variables by name, as Environment.Names.
func (m *Manager) EnvNames() []EnvName {
	return m.opts.Environment.Names()
}
