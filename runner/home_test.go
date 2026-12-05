package runner_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/runner"
)

// A run gets HOME at the workspace's home, ATKINS_DB naming the home's
// history and the instance's mirror, and what the instance keeps in the
// server's HOME stays in use: the kept list, and nothing else.
func TestHomeEnv(t *testing.T) {
	t.Parallel()
	environ := []string{"PATH=/bin", "HOME=/root", "GOPATH=/go"}
	env := runner.HomeEnv(environ, "/data/malta/home")
	assert.Equal(t, []string{
		"DOCKER_CONFIG=/root/.docker",
		"CLAUDE_CONFIG_DIR=/root/.claude",
		"XDG_CACHE_HOME=/root/.cache",
		"HOME=/data/malta/home",
		"TASK_UI_HOME=/data/malta/home",
		"ATKINS_DB=/data/malta/home/.atkins/atkins.db:/root/.atkins/atkins.db",
	}, env, "GOPATH, set by the server, stays")
}

// The server's HOME is no fallback: a run with a home gets it even when
// the home is the server's own, and a server without a HOME leaves the
// kept variables alone and the mirror out.
func TestHomeEnv_server(t *testing.T) {
	t.Parallel()
	assert.Equal(t, []string{
		"DOCKER_CONFIG=/root/.docker",
		"CLAUDE_CONFIG_DIR=/root/.claude",
		"XDG_CACHE_HOME=/root/.cache",
		"GOPATH=/root/go",
		"HOME=/root",
		"TASK_UI_HOME=/root",
		"ATKINS_DB=/root/.atkins/atkins.db:/root/.atkins/atkins.db",
	}, runner.HomeEnv([]string{"HOME=/root"}, "/root"))
	assert.Equal(t, []string{
		"HOME=/data/home",
		"TASK_UI_HOME=/data/home",
		"ATKINS_DB=/data/home/.atkins/atkins.db",
	}, runner.HomeEnv([]string{"PATH=/bin"}, "/data/home"))
	assert.Nil(t, runner.HomeEnv([]string{"HOME=/root"}, ""), "no workspace known")
}

// A run appends the prompt files of its workspace and project homes, the workspace first and the project nearest last.
func TestContextEnv(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	workspace := filepath.Join(root, "malta", "agent-data")
	project := filepath.Join(root, "malta", "tree", "task-ui", "agent-data")
	writeHome(t, filepath.Join(workspace, "AGENTS.md"), "workspace rules\n")
	writeHome(t, filepath.Join(workspace, "prompts", "context.md"), "workspace context\n")
	writeHome(t, filepath.Join(workspace, "prompts", "TOOLS.md"), "workspace tools\n")
	writeHome(t, filepath.Join(project, "AGENTS.md"), "project rules\n")
	writeHome(t, filepath.Join(project, "prompts", "context.md"), "project context\n")
	assert.Equal(t, []string{"TASK_UI_SYSTEM_CONTEXT=workspace rules\n\nworkspace context\n\nworkspace tools\n\nproject rules\n\nproject context"}, runner.ContextEnv(workspace, project))
	assert.Equal(t, []string{"TASK_UI_SYSTEM_CONTEXT=workspace rules\n\nworkspace context\n\nworkspace tools"}, runner.ContextEnv(workspace, workspace), "the same home reads once")
	assert.Nil(t, runner.ContextEnv("", filepath.Join(root, "none")), "no file, no variable")
}

// ProjectHome names the context beside the nearest checkout above a directory, none outside a tree.
func TestProjectHome(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	project := filepath.Join(root, "malta", "tree", "task-ui")
	home := filepath.Join(project, "agent-data")
	writeHome(t, filepath.Join(home, "prompts", "context.md"), "context\n")
	assert.Equal(t, home, runner.ProjectHome(filepath.Join(project, "tree", "pkg", "runner")))
	assert.Equal(t, home, runner.ProjectHome(filepath.Join(project, "tree")))
	assert.Equal(t, "", runner.ProjectHome(filepath.Join(root, "malta", "agent-data")), "the workspace home is not a project")
}

// writeHome writes body to path under dir, with the directories it needs.
func writeHome(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
