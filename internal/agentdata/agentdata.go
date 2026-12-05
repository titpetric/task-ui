// Package agentdata renders and versions the context directory a workspace or a project starts with.
package agentdata

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/titpetric/task-ui/templates"
)

// Kind names the template tree a context directory starts from.
type Kind string

// The two kinds of context directory.
const (
	Workspace Kind = "workspace"
	Project   Kind = "project"
)

// Dir is the context directory's name under a workspace or project directory.
const Dir = "agent-data"

// identity is the author every template commit is made as.
var identity = []string{
	"GIT_AUTHOR_NAME=task-ui", "GIT_AUTHOR_EMAIL=task-ui@localhost",
	"GIT_COMMITTER_NAME=task-ui", "GIT_COMMITTER_EMAIL=task-ui@localhost",
}

// Render writes the template files of kind under dir: every AGENTS.md as rendered, the rest missing only.
func Render(kind Kind, dir string) error {
	root := path.Join(string(kind), Dir)
	return fs.WalkDir(templates.FS, root, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(name, root+"/")
		at := filepath.Join(dir, filepath.FromSlash(rel))
		body, err := fs.ReadFile(templates.FS, name)
		if err != nil {
			return err
		}
		if current, err := os.ReadFile(at); err == nil && (bytes.Equal(current, body) || filepath.Base(rel) != "AGENTS.md") {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			return err
		}
		return os.WriteFile(at, body, 0o644)
	})
}

// tracked are the files a context repository commits; a secret beside them, such as .ssh, never.
var tracked = []string{"AGENTS.md", "actions", "artifacts", "index", "logs", "memory", "optim", "prompts", "scratchpad", "state", "tools", "wiki"}

// Commit makes dir a git repository when it has none, and commits its context files when they changed.
func Commit(ctx context.Context, dir, message string) error {
	if _, err := os.Stat(filepath.Join(dir, ".git")); errors.Is(err, os.ErrNotExist) {
		if err := git(ctx, dir, "init", "-b", "main"); err != nil {
			return err
		}
	}
	paths := make([]string, 0, len(tracked))
	for _, name := range tracked {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			paths = append(paths, name)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	if err := git(ctx, dir, append([]string{"add", "-A", "--"}, paths...)...); err != nil {
		return err
	}
	out, err := gitOut(ctx, dir, append([]string{"status", "--porcelain", "--"}, paths...)...)
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) == "" {
		return nil
	}
	return git(ctx, dir, "-c", "user.name=task-ui", "-c", "user.email=task-ui@localhost", "commit", "-m", message)
}

// Remote adds dataDir/internal/git/name.git as the internal remote of dir, making the bare repository, and pushes main to it.
func Remote(ctx context.Context, dataDir, name, dir string) error {
	bare := filepath.Join(dataDir, "internal", "git", name+".git")
	if _, err := os.Stat(bare); errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(bare), 0o755); err != nil {
			return err
		}
		if err := git(ctx, filepath.Dir(bare), "init", "--bare", bare); err != nil {
			return err
		}
	}
	if _, err := gitOut(ctx, dir, "remote", "get-url", "internal"); err != nil {
		if err := git(ctx, dir, "remote", "add", "internal", bare); err != nil {
			return err
		}
	} else if err := git(ctx, dir, "remote", "set-url", "internal", bare); err != nil {
		return err
	}
	return git(ctx, dir, "push", "internal", "main")
}

// Ensure renders, commits and pushes a workspace or project context: the workspace kind named w<id>, the project kind p<id>.
func Ensure(ctx context.Context, dataDir string, kind Kind, id, dir, message string) error {
	if err := Render(kind, dir); err != nil {
		return err
	}
	if err := Commit(ctx, dir, message); err != nil {
		return err
	}
	return Remote(ctx, dataDir, string(kind[:1])+id, dir)
}

// git runs a git command in dir and returns its error with git's output.
func git(ctx context.Context, dir string, args ...string) error {
	_, err := gitOut(ctx, dir, args...)
	return err
}

// gitOut runs a git command in dir with the template identity and returns its trimmed output.
func gitOut(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), identity...)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, text)
	}
	return text, nil
}
