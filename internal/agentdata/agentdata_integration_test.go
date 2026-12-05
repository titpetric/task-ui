//go:build integration

package agentdata_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/internal/agentdata"
)

// git runs a git command in dir and returns its output.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestCommit(t *testing.T) {
	t.Parallel()
	ctx, dir := context.Background(), t.TempDir()
	if err := agentdata.Render(agentdata.Workspace, dir); err != nil {
		t.Fatal(err)
	}
	if err := agentdata.Commit(ctx, dir, "first"); err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir, "log", "--format=%an <%ae> %s"); got != "task-ui <task-ui@localhost> first" {
		t.Fatalf("commit: %q", got)
	}
	// A tree with no change takes no commit.
	if err := agentdata.Commit(ctx, dir, "second"); err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("commits: %s", got)
	}
}

func TestRemote(t *testing.T) {
	t.Parallel()
	ctx, data := context.Background(), t.TempDir()
	dir := filepath.Join(data, "workspace", "agent-data")
	if err := agentdata.Render(agentdata.Workspace, dir); err != nil {
		t.Fatal(err)
	}
	if err := agentdata.Ensure(ctx, data, agentdata.Workspace, "1", dir, "seed"); err != nil {
		t.Fatal(err)
	}
	bare := filepath.Join(data, "internal", "git", "w1.git")
	if got := git(t, bare, "log", "--format=%s", "main"); got != "seed" {
		t.Fatalf("bare log: %q", got)
	}
	// A second ensure adds the remote once and pushes the same commit.
	if err := agentdata.Ensure(ctx, data, agentdata.Workspace, "1", dir, "seed"); err != nil {
		t.Fatal(err)
	}
	if got := git(t, dir, "remote", "get-url", "internal"); got != bare {
		t.Fatalf("remote: %q", got)
	}
}

func TestEnsure(t *testing.T) {
	t.Parallel()
	ctx, data := context.Background(), t.TempDir()
	dir := filepath.Join(data, "project", "p1", agentdata.Dir)
	if err := agentdata.Ensure(ctx, data, agentdata.Project, "1", dir, "seed"); err != nil {
		t.Fatal(err)
	}
	bare := filepath.Join(data, "internal", "git", "p1.git")
	if got := git(t, bare, "rev-list", "--count", "main"); got != "1" {
		t.Fatalf("bare commits: %s", got)
	}
}
