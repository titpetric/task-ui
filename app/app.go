package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/note"
	"github.com/titpetric/task-ui/feature/scheduler"
	"github.com/titpetric/task-ui/feature/search"
	"github.com/titpetric/task-ui/feature/workflow"
	"github.com/titpetric/task-ui/integration/ssh/diskusage"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/internal/migration"
	"github.com/titpetric/task-ui/phpfront"
	"github.com/titpetric/task-ui/runner"
	"github.com/titpetric/task-ui/storage"
)

// App is a running instance: its dependencies, the runner, the scheduler
// and the handler that serves the API and the pages.
//
// Storage holds every storage driver and Services everything built over
// them, each constructed once in New. What fills the rest is in
// app_wire.go, which is the whole of the assembly: the instance's own
// parts and the router that mounts them.
type App struct {
	Config    *Config
	Storage   *AppStorage
	Services  *AppServices
	Runner    *runner.Manager
	Scheduler *scheduler.Loop
	Workflows *workflow.Runner
	Catalogue *Catalogue
	Guard     *access.Guard
	// Board is the notes board and the chat.
	Board *note.Board
	// Failures triages a failed run a user started, nil without a model.
	Failures *note.FailureWatch
	// Search indexes documentation and job targets for the API and MCP.
	Search *search.Indexer
	// UsersFile is the password file, nil when there is none.
	UsersFile *UsersFile
	// Modules are the plugins written in PHP, served under /m.
	Modules *phpfront.Manager
	// Front is the front end being ported, served under FrontBase.
	Front *phpfront.Front
	// Telemetry is the tracer and the dashboard at /debug/oida, Services.Telemetry.
	Telemetry *Telemetry

	// setupOn is true while the default admin waits for the setup page.
	setupOn atomic.Bool
	// crashed says the previous process did not shut down cleanly.
	crashed bool

	handler http.Handler
	addr    atomic.Pointer[string]
}

// New opens the database and builds the instance over it.
func New(ctx context.Context, cfg *Config, version string) (*App, error) {
	db, err := openStorage(ctx, cfg)
	if err != nil {
		return nil, err
	}
	a := &App{Config: cfg, Storage: NewAppStorage(db)}
	// prepare first: it fills the default key folder the services' keystore reads.
	if err := a.prepare(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if a.Services, err = NewAppServices(cfg, a.Storage); err != nil {
		db.Close()
		return nil, err
	}
	a.Telemetry = a.Services.Telemetry
	if err := a.wire(version); err != nil {
		db.Close()
		return nil, err
	}
	return a, nil
}

// openStorage makes the data directories and opens the database.
func openStorage(ctx context.Context, cfg *Config) (storage.DB, error) {
	for _, dir := range []string{cfg.DataDir, cfg.RecordingsDir(), cfg.ArtifactsDir()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(cfg.ClaudeDir(), 0o700); err != nil {
		return nil, err
	}
	db, err := storage.OpenAndMigrate(ctx, cfg.DB, Migrations())
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", cfg.DB, err)
	}
	return db, nil
}

// prepare reads the users, adds the default workspace and settles what the previous process left.
func (a *App) prepare(ctx context.Context) error {
	crashed, err := markRunning(a.Config.RunStateFile())
	if err != nil {
		return fmt.Errorf("run state: %w", err)
	}
	if err := a.seed(ctx); err != nil {
		return err
	}
	if err := a.importRoles(ctx); err != nil {
		return err
	}
	if err := a.seedCleanup(ctx); err != nil {
		return err
	}
	if err := a.restructure(ctx); err != nil {
		return fmt.Errorf("restructuring the workspaces: %w", err)
	}
	if err := a.ensureWorkspaces(ctx); err != nil {
		return err
	}
	if err := a.ensureKeys(ctx); err != nil {
		return err
	}
	if err := a.migrateSecrets(ctx); err != nil {
		return err
	}
	n, err := a.Storage.Runs.KillActive(ctx)
	if err != nil {
		return err
	}
	// A killed run with no marker is an upgrade or a lost marker: treat it as a crash too.
	a.crashed = crashed || n > 0
	if n > 0 {
		slog.Warn("runs left running by the previous process marked killed", "count", n)
	}
	n, err = a.Storage.Runs.FailQueued(ctx, model.QueuedLost)
	if err != nil {
		return err
	}
	if n > 0 {
		slog.Warn("runs left queued by the previous process marked failed", "count", n)
	}
	return a.Storage.WorkflowRuns.Interrupt(ctx, "task-ui restarted while it ran")
}

// seed writes the password file to storage, and leaves the users as they are without one.
func (a *App) seed(ctx context.Context) error {
	if a.Config.Htpasswd == "" {
		slog.Warn("no password file: nobody new can sign in", "hint", "task-ui passwd <user> makes <data>/.htpasswd")
		return nil
	}
	a.UsersFile = NewUsersFile(a.Config.Htpasswd)
	if err := a.seedAdmin(ctx); err != nil {
		return fmt.Errorf("seeding the first admin: %w", err)
	}
	created, removed, err := a.UsersFile.Sync(ctx, a.Storage.Users, a.Storage.Passwords)
	if errors.Is(err, os.ErrNotExist) {
		// Not made yet: start anyway, the watcher reads it once it exists,
		// so `task-ui passwd` works against a running instance.
		slog.Warn("no password file yet: nobody new can sign in until it is made", "file", a.Config.Htpasswd, "hint", "task-ui passwd <user>")
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading users: %w", err)
	}
	slog.Info("users read from the password file", "file", a.Config.Htpasswd, "created", created, "removed", removed)
	return a.settleSetup(ctx)
}

// Handler returns what serves the API and the pages.
func (a *App) Handler() http.Handler {
	return a.handler
}

// Addr returns the address Serve listens on, once Serve has started.
func (a *App) Addr() string {
	if addr := a.addr.Load(); addr != nil {
		return *addr
	}
	return ""
}

// Run listens on the configured address and serves until the context ends.
func (a *App) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", a.Config.Listen)
	if err != nil {
		return err
	}
	return a.Serve(ctx, ln)
}

// Serve serves on ln until the context ends, then kills the running jobs.
func (a *App) Serve(ctx context.Context, ln net.Listener) error {
	addr := ln.Addr().String()
	a.addr.Store(&addr)
	slog.Info("task-ui listening", "addr", addr, "root", a.Config.Root)

	go a.Scheduler.Run(ctx)
	if a.Failures != nil {
		go a.Failures.Run(ctx)
	}
	if err := a.Search.Trigger(ctx); err != nil {
		slog.Error("the search index did not start", "err", err)
	}
	if folders, err := a.Storage.Workspaces.Folders(ctx); err != nil {
		slog.Error("the ask index could not list workspaces", "err", err)
	} else {
		go triggerAskIndexes(context.WithoutCancel(ctx), a.Config.Root, folders)
	}
	if a.UsersFile != nil {
		go a.UsersFile.Watch(ctx, a.Storage.Users, a.Storage.Passwords, func(err error) { slog.Error("re-reading the password file", "err", err) })
	}
	server := &http.Server{Handler: a.handler, ReadHeaderTimeout: 10 * time.Second}
	errs := make(chan error, 1)
	go func() { errs <- server.Serve(ln) }()

	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
		return a.shutdown(server)
	}
}

// shutdown waits for the live turns in flight, then ends the runs and the server.
func (a *App) shutdown(server *http.Server) error {
	a.Board.Close()
	if a.Board.Live != nil {
		drain, cancel := context.WithTimeout(context.Background(), a.Config.Drain)
		a.Board.Live.Shutdown(drain)
		cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.Config.Grace+5*time.Second)
	defer cancel()
	a.Runner.Shutdown(ctx)
	stopErr := server.Shutdown(ctx)
	if err := clearRunning(a.Config.RunStateFile()); err != nil {
		slog.Warn("run state not cleared", "err", err)
	}
	if stopErr != nil && !errors.Is(stopErr, context.DeadlineExceeded) {
		return stopErr
	}
	return nil
}

// Close releases the database.
func (a *App) Close() error {
	return a.Storage.DB.Close()
}

// restructure moves the data directory to the tree and agent-data layout.
func (a *App) restructure(ctx context.Context) error {
	rows, err := a.Storage.Workspaces.List(ctx)
	if err != nil {
		return err
	}
	return migration.Run(ctx, migration.Options{
		Root: a.Config.Root, Data: a.Config.DataDir, Workspaces: rows, Projects: a.Storage.Projects, Log: slog.Default(),
	})
}

// ensureWorkspaces makes each workspace's context and tree.
func (a *App) ensureWorkspaces(ctx context.Context) error {
	workspaces := a.Storage.Workspaces
	rows, err := workspaces.List(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := folder.Ensure(a.Config.Root, row.Folder); err != nil {
			return err
		}
	}
	return nil
}

// storageItems names what the Storage table of the Instance page measures.
func storageItems(cfg *Config, workspaces *storage.WorkspaceStorage, serverHome string) func() []diskusage.Item {
	return func() []diskusage.Item {
		db, _, _ := strings.Cut(cfg.DB, "?")
		items := []diskusage.Item{
			{Name: "task-ui database", Where: db, Paths: []string{db, db + "-wal", db + "-shm"}},
			{Name: "Recordings", Where: cfg.RecordingsDir(), Paths: []string{cfg.RecordingsDir()}},
			{Name: "Artifacts", Where: cfg.ArtifactsDir(), Paths: []string{cfg.ArtifactsDir()}},
		}
		rows, _ := workspaces.List(context.Background())
		for _, row := range rows {
			history := filepath.Join(folder.HomeDir(cfg.Root, row.Folder), ".atkins", "atkins.db")
			items = append(items, diskusage.Item{Name: "Tool history · " + row.Folder, Where: history, Paths: []string{history, history + "-wal", history + "-shm"}})
		}
		if serverHome != "" {
			history := filepath.Join(serverHome, ".atkins", "atkins.db")
			items = append(items, diskusage.Item{Name: "Tool history · instance", Where: history, Paths: []string{history, history + "-wal", history + "-shm"}})
		}
		for _, row := range rows {
			src := folder.SrcDir(cfg.Root, row.Folder)
			items = append(items, diskusage.Item{Name: "Checkouts · " + row.Folder, Where: src, Paths: []string{src}})
		}
		return items
	}
}
