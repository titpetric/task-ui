package app

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/feature/artifacts"
	"github.com/titpetric/task-ui/feature/scheduler"
	"github.com/titpetric/task-ui/internal/folder"
	"github.com/titpetric/task-ui/internal/retention"
	"github.com/titpetric/task-ui/storage"
)

// NewCleaner returns the cleaner over db; serverHome holds the instance's own tool history.
func NewCleaner(db storage.DB, cfg *Config, serverHome string) *retention.Cleaner {
	return newCleaner(NewAppStorage(db), cfg, newArtifactStore(cfg), serverHome)
}

// newCleaner returns the cleaner over s, pruning the artifact history in store.
func newCleaner(s *AppStorage, cfg *Config, store *artifactstore.Store, serverHome string) *retention.Cleaner {
	return &retention.Cleaner{
		DB: s.DB, DBPath: cfg.DB,
		Values:        s.Settings,
		Runs:          s.Runs,
		Summaries:     s.RunSummaries,
		Notes:         s.Notes,
		Flows:         s.WorkflowRuns,
		Artifacts:     s.Artifacts,
		Store:         store,
		SecretReads:   s.SecretReads,
		Tokens:        s.Tokens,
		Sessions:      s.Sessions,
		RecordingsDir: cfg.RecordingsDir(),
		Tooling:       toolHistory(cfg, s.Workspaces, serverHome),
		Atkins:        atkins(),
		Self:          os.Getenv("TASK_UI_RUN_ID"),
		Now:           cfg.Clock(),
	}
}

// toolHistory returns the atkins.db files the Tool history row measures.
func toolHistory(cfg *Config, workspaces *storage.WorkspaceStorage, serverHome string) func() []string {
	return func() []string {
		var files []string
		rows, _ := workspaces.List(context.Background())
		for _, row := range rows {
			files = append(files, filepath.Join(folder.HomeDir(cfg.Root, row.Folder), ".atkins", "atkins.db"))
		}
		if serverHome != "" {
			files = append(files, filepath.Join(serverHome, ".atkins", "atkins.db"))
		}
		return files
	}
}

// atkins returns a run of the atkins binary on PATH, nil when there is none.
func atkins() func(ctx context.Context, args ...string) ([]byte, error) {
	path, err := exec.LookPath("atkins")
	if err != nil {
		slog.Warn("atkins not on PATH: the cleanup measures the tool history and prunes none of it")
		return nil
	}
	return func(ctx context.Context, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, path, args...).CombinedOutput()
	}
}

// seededCleanup is the setting that says the @cleanup schedule went in.
const seededCleanup = "cleanup.seeded"

// seedCleanup adds the daily schedule of @cleanup once, in the first workspace, run as the first admin by name.
func (a *App) seedCleanup(ctx context.Context) error {
	settings := a.Storage.Settings
	values, err := settings.Values(ctx)
	if err != nil {
		return err
	}
	if seeded := values[seededCleanup]; seeded != "" {
		if schedule, err := a.Storage.Schedules.Get(ctx, seeded); err == nil {
			if _, err := a.Storage.Workspaces.GetByFolder(ctx, schedule.Folder); err == nil {
				return nil
			}
		}
	}
	var admin *model.User
	if users, err := a.Storage.Users.List(ctx); err == nil {
		for i := range users {
			if users[i].CanAdmin() {
				admin = &users[i]
				break
			}
		}
	}
	if admin == nil {
		return nil
	}
	spaces, err := a.Storage.Workspaces.List(ctx)
	if err != nil || len(spaces) == 0 {
		return err
	}
	space := spaces[0]
	next, err := scheduler.NextRun("@daily", a.Config.Clock()())
	if err != nil {
		return err
	}
	schedule := &model.Schedule{WorkspaceID: space.ID, Folder: space.Folder, Job: folder.CleanupID, UserID: admin.ID, UserName: admin.Name, Expression: "@daily", Enabled: 1, NextRunAt: &next}
	if err := a.Storage.Schedules.Create(ctx, schedule); err != nil {
		return err
	}
	slog.Info("scheduled the data retention cleanup", "job", space.Folder+"/"+folder.CleanupID, "expression", "@daily", "user", admin.Name)
	return settings.Set(ctx, map[string]string{seededCleanup: schedule.ID})
}
