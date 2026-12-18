//go:build integration

package migration_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/migration"
	"github.com/titpetric/task-ui/storage"

	_ "modernc.org/sqlite"
)

// quiet is the logger a migration test writes through.
var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// fixture is a root laid out the way the migration finds it.
type fixture struct {
	ctx      context.Context
	root     string
	data     string
	projects *storage.ProjectStorage
	ws       model.Workspace
}

// oldLayout writes a home, two checkouts under src, one at the root, and a
// loose entry at the root.
func oldLayout(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	data := t.TempDir()
	root := filepath.Join(data, "workspaces")
	f := &fixture{ctx: ctx, root: root, data: data, projects: storage.NewProjectStorage(db), ws: model.Workspace{ID: "1", Folder: "malta", Title: "Malta"}}
	write(t, filepath.Join(root, "malta", "home", "prompts", "context.md"), "mine\n")
	write(t, filepath.Join(root, "malta", "src", "apps", "README.md"), "apps\n")
	write(t, filepath.Join(root, "malta", "src", "apps", ".git", "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(root, "malta", "vhosts", ".git", "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(root, "loose.txt"), "old\n")
	project := &model.Project{ID: "1", Folder: "malta/apps", WorkspaceID: "1", Title: "apps"}
	if err := f.projects.Create(ctx, project); err != nil {
		t.Fatal(err)
	}
	return f
}

// run migrates the fixture.
func (f *fixture) run(t *testing.T) {
	t.Helper()
	err := migration.Run(f.ctx, migration.Options{
		Root: f.root, Data: f.data, Workspaces: []model.Workspace{f.ws}, Projects: f.projects, Log: quiet,
	})
	if err != nil {
		t.Fatal(err)
	}
}

// write makes a file and its directory.
func write(t *testing.T, name, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// read returns a file's content.
func read(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// git runs a git command in dir and returns its trimmed output.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestRun(t *testing.T) {
	t.Parallel()
	f := oldLayout(t)
	f.run(t)

	// The old home is the context, its files kept and the templates added.
	if got := read(t, filepath.Join(f.root, "malta", "agent-data", "prompts", "context.md")); got != "mine\n" {
		t.Fatalf("context: %q", got)
	}
	if body := read(t, filepath.Join(f.root, "malta", "agent-data", "AGENTS.md")); !strings.Contains(body, "Do not edit any AGENTS.md") {
		t.Fatal("the workspace context has no AGENTS.md")
	}
	// A checkout under src is nested under the project, its row kept.
	if got := read(t, filepath.Join(f.root, "malta", "tree", "apps", "tree", "README.md")); got != "apps\n" {
		t.Fatalf("checkout: %q", got)
	}
	if _, err := os.Stat(filepath.Join(f.root, "malta", "tree", "apps", "agent-data", "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	// A stray checkout gets a project row and the same layout.
	vhosts, err := f.projects.GetByFolder(f.ctx, "malta/vhosts")
	if err != nil {
		t.Fatal(err)
	}
	if vhosts.WorkspaceID != "1" {
		t.Fatalf("workspace: %q", vhosts.WorkspaceID)
	}
	if _, err := os.Stat(filepath.Join(f.root, "malta", "tree", "vhosts", "tree", ".git")); err != nil {
		t.Fatal(err)
	}
	// The index lists the projects, and the loose root entry is out of the way.
	index := read(t, filepath.Join(f.root, "malta", "agent-data", "index", "tree.md"))
	for _, name := range []string{"apps", "vhosts", "tree/vhosts/tree"} {
		if !strings.Contains(index, name) {
			t.Fatalf("index misses %q:\n%s", name, index)
		}
	}
	if _, err := os.Stat(filepath.Join(f.data, "legacy-root", "loose.txt")); err != nil {
		t.Fatal(err)
	}
	// Each context is a repository pushed to its bare remote.
	for _, dir := range []string{
		filepath.Join(f.root, "malta", "agent-data"),
		filepath.Join(f.root, "malta", "tree", "apps", "agent-data"),
	} {
		if got := git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
			t.Fatalf("%s commits: %s", dir, got)
		}
	}
	for _, bare := range []string{"w1.git", "p1.git", "p" + vhosts.ID + ".git"} {
		at := filepath.Join(f.data, "internal", "git", bare)
		if got := git(t, at, "rev-list", "--count", "main"); got != "1" {
			t.Fatalf("%s commits: %s", bare, got)
		}
	}
}

func TestRunTwice(t *testing.T) {
	t.Parallel()
	f := oldLayout(t)
	f.run(t)
	f.run(t)
	projects, err := f.projects.List(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 2 {
		t.Fatalf("projects: %d", len(projects))
	}
	if got := git(t, filepath.Join(f.root, "malta", "agent-data"), "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("the second run committed: %s", got)
	}
}

// A directory under the root that holds a workspace is not a stray checkout.
func TestRunKeepsAWorkspaceDirectory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := storage.OpenAndMigrate(ctx, ":memory:", app.Migrations())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	data := t.TempDir()
	root := filepath.Join(data, "workspaces")
	write(t, filepath.Join(root, "def", "agent-data", "prompts", "context.md"), "mine\n")
	write(t, filepath.Join(root, "checkout", ".git", "HEAD"), "ref: refs/heads/main\n")
	ws := model.Workspace{ID: "1", Folder: model.Default, Title: model.Default}
	err = migration.Run(ctx, migration.Options{
		Root: root, Data: data, Workspaces: []model.Workspace{ws},
		Projects: storage.NewProjectStorage(db), Log: quiet,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "def", "agent-data", "prompts", "context.md")); err != nil {
		t.Fatalf("the workspace moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(data, "legacy-root", "checkout")); err != nil {
		t.Fatalf("the stray checkout stayed: %v", err)
	}
}

// A workspace with no directory gets its context and tree.
func TestRunMissingWorkspace(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	db, err := storage.OpenAndMigrate(context.Background(), ":memory:", app.Migrations())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ws := model.Workspace{ID: "w2", Folder: "miguel", Title: "Miguel"}
	err = migration.Run(context.Background(), migration.Options{
		Root: filepath.Join(data, "workspaces"), Data: data, Workspaces: []model.Workspace{ws},
		Projects: storage.NewProjectStorage(db), Log: quiet,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"agent-data", "tree"} {
		info, err := os.Stat(filepath.Join(data, "workspaces", "miguel", dir))
		if err != nil || !info.IsDir() {
			t.Fatalf("%s: %v", dir, err)
		}
	}
}
