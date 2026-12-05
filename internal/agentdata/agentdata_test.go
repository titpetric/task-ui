package agentdata_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/internal/agentdata"
)

// read returns a file's content.
func read(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestKind(t *testing.T) {
	t.Parallel()
	if agentdata.Workspace != "workspace" || agentdata.Project != "project" || agentdata.Dir != "agent-data" {
		t.Fatalf("kinds changed: %q %q %q", agentdata.Workspace, agentdata.Project, agentdata.Dir)
	}
}

func TestRender(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := agentdata.Render(agentdata.Project, dir); err != nil {
		t.Fatal(err)
	}
	agents := filepath.Join(dir, "AGENTS.md")
	if !strings.Contains(read(t, agents), "Do not edit any AGENTS.md") {
		t.Fatal("AGENTS.md does not carry the managed line")
	}
	// A file the user edited stays as it is on the next render.
	context := filepath.Join(dir, "prompts", "context.md")
	if err := os.WriteFile(context, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := agentdata.Render(agentdata.Project, dir); err != nil {
		t.Fatal(err)
	}
	if got := read(t, context); got != "mine\n" {
		t.Fatalf("render rewrote a file: %q", got)
	}
	// A managed AGENTS.md is rendered again, and an edit of it does not survive.
	if err := os.WriteFile(agents, []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := agentdata.Render(agentdata.Project, dir); err != nil {
		t.Fatal(err)
	}
	if got := read(t, agents); got == "edited\n" {
		t.Fatal("render kept an edit of a managed file")
	}
}
