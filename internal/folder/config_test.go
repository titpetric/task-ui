package folder

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/titpetric/task-ui/app/model"
)

func TestConfig_Apply(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Makefile"), "build:\n\tgo build\n")
	f := Load("tools", dir)
	Config{Title: "Tools", Description: "The tools", Allow: []string{"ops"}, Command: "gmake", Jobs: map[string][]string{"build": {"admin"}}}.Apply(f)
	if f.Title != "Tools" || f.Description != "The tools" || !slices.Equal(f.Allow, []string{"ops"}) {
		t.Fatalf("overrides: %+v", f)
	}
	if !slices.Equal(f.Sources[0].Command, []string{"gmake"}) || !slices.Equal(f.Job("build").Command, []string{"gmake", "build"}) {
		t.Fatalf("command override: %v %v", f.Sources[0].Command, f.Job("build").Command)
	}
	if !slices.Equal(f.Job("build").Allow, []string{"admin"}) {
		t.Fatalf("job allow: %+v", f.Job("build"))
	}

	// A project that names its sources reads every one.
	write(t, filepath.Join(dir, "package.json"), `{"scripts": {"build": "vite build"}}`)
	f = Load("tools", dir, "make", "npm")
	Config{Command: "gmake", Commands: map[string]string{"npm": "pnpm run"}}.Apply(f)
	if !slices.Equal(f.Job("make:build").Command, []string{"make", "build"}) {
		t.Fatalf("command applies to a single source only: %v", f.Job("make:build").Command)
	}
	if !slices.Equal(f.Job("npm:build").Command, []string{"pnpm", "run", "build"}) {
		t.Fatalf("per kind command: %v", f.Job("npm:build").Command)
	}
}

func TestWorkspaceConfigsOf(t *testing.T) {
	t.Parallel()
	configs := WorkspaceConfigsOf([]model.Workspace{{Folder: "acme", Shallow: true, Hours: "9-17"}})
	if len(configs) != 1 || configs[0].ID != "acme" || !configs[0].Shallow || configs[0].Hours != "9-17" {
		t.Fatalf("workspaces: %+v", configs)
	}
}

func TestConfigOf(t *testing.T) {
	t.Parallel()
	project := &model.Project{
		Folder:      "infra",
		Title:       "Infrastructure",
		Description: "Deploys",
		Allow:       model.EncodeList([]string{"ops"}),
		Commands:    model.EncodeStrings(map[string]string{"make": "gmake"}),
		Sources:     model.EncodeList([]string{"make"}),
		JobAllow:    model.EncodeMap(map[string][]string{"build": {"admin"}}),
	}
	cfg := ConfigOf(project)
	if cfg.ID != "infra" || cfg.Title != "Infrastructure" || cfg.Description != "Deploys" {
		t.Fatalf("identity: %+v", cfg)
	}
	if !slices.Equal(cfg.Allow, []string{"ops"}) || cfg.Commands["make"] != "gmake" || !slices.Equal(cfg.Sources, []string{"make"}) || !slices.Equal(cfg.Jobs["build"], []string{"admin"}) {
		t.Fatalf("lists: %+v", cfg)
	}
	if empty := ConfigOf(nil); empty.ID != "" {
		t.Fatalf("nil project: %+v", empty)
	}
}

func TestConfigsOf(t *testing.T) {
	t.Parallel()
	configs := ConfigsOf([]model.Project{{Folder: "a"}, {Folder: "b"}})
	if len(configs) != 2 || configs[1].ID != "b" {
		t.Fatalf("configs: %+v", configs)
	}
}
