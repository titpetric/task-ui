package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Git runs git for the folders: the clone that adds a project, the pull
// before every run, and the facts the pages show. A clone and a pull
// authenticate with the key Keys hands out, in an ssh agent for the
// length of the command; nil Keys leaves ssh to itself.
type Git struct {
	Keys Keys
	// Triage names the case a failure is, "" when no model is available.
	Triage func(ctx context.Context, dir, failure, status string) (string, error)
}

// ErrNotRepo reports a folder without a .git directory.
var ErrNotRepo = errors.New("not a git repository")

// IsRepo reports whether dir is a git checkout.
func (g *Git) IsRepo(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && info.IsDir()
}

// Checkout returns the checkout dir belongs to, dir or the nearest parent at most levels up, or "" for none.
// A folder's levels are its depth below the root, so the search stays inside the root.
func (g *Git) Checkout(dir string, levels int) string {
	for i := 0; i <= levels; i++ {
		if g.IsRepo(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// env returns the environment git runs with: no prompts, and for a
// command that reaches a remote, ssh with the key Keys hands out. The
// cleanup ends its agent.
func (g *Git) env(ctx context.Context, remote bool) ([]string, func(), error) {
	env := append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if !remote || g.Keys == nil {
		return env, func() {}, nil
	}
	agent, public, err := g.Keys.GitAgent(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("the git key: %w", err)
	}
	parts := []string{"ssh", "-o", "StrictHostKeyChecking=accept-new", "-o", "UserKnownHostsFile=" + shellQuote(g.Keys.KnownHosts())}
	if agent != nil {
		// The public half names the key; the agent signs with it, and no
		// private key touches the disk.
		parts = append(parts, "-o", "IdentitiesOnly=yes", "-o", "IdentityAgent="+shellQuote(agent.Socket), "-i", shellQuote(public))
	}
	env = append(env, "GIT_SSH_COMMAND="+strings.Join(parts, " "))
	return env, func() { _ = agent.Close() }, nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (g *Git) run(ctx context.Context, dir string, w io.Writer, args ...string) error {
	env, cleanup, err := g.env(ctx, len(args) > 0 && reaches(args[0]))
	if err != nil {
		return err
	}
	defer cleanup()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = w
	cmd.Stderr = w
	return cmd.Run()
}

// reaches reports whether a git subcommand talks to the remote, so it runs with the key.
func reaches(command string) bool {
	switch command {
	case "clone", "pull", "fetch", "push", "ls-remote":
		return true
	}
	return false
}

func (g *Git) output(dir string, args ...string) (string, error) {
	out, err := g.capture(context.Background(), dir, 10*time.Second, args...)
	if err != nil {
		return "", err
	}
	return out, nil
}

// capture returns a git command's output, git's own error text when it fails, bounded by timeout.
func (g *Git) capture(ctx context.Context, dir string, timeout time.Duration, args ...string) (string, error) {
	var out bytes.Buffer
	run, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	err := g.run(run, dir, &out, args...)
	return strings.TrimSpace(out.String()), err
}

// write runs a git command of a mend, its output in w, bounded by timeout.
func (g *Git) write(ctx context.Context, dir string, w io.Writer, timeout time.Duration, args ...string) error {
	run, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return g.run(run, dir, w, args...)
}

// Info returns the remote, branch and last commit of a checkout, or nil
// for a folder that is not one.
func (g *Git) Info(dir string) *Info {
	if !g.IsRepo(dir) {
		return nil
	}
	info := &Info{}
	info.Remote, _ = g.output(dir, "remote", "get-url", "origin")
	info.Branch, _ = g.output(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if last, err := g.output(dir, "log", "-1", "--format=%h%x00%s%x00%cI"); err == nil {
		parts := strings.SplitN(last, "\x00", 3)
		if len(parts) == 3 {
			info.Commit = parts[0]
			info.Subject = parts[1]
			info.When, _ = time.Parse(time.RFC3339, parts[2])
		}
	}
	return info
}

// LastCommit returns the time of a checkout's last commit, its committer
// date, in one git command; zero for a folder that is no checkout or has
// no commit.
func (g *Git) LastCommit(dir string) time.Time {
	if !g.IsRepo(dir) {
		return time.Time{}
	}
	last, err := g.output(dir, "log", "-1", "--format=%cI")
	if err != nil {
		return time.Time{}
	}
	when, _ := time.Parse(time.RFC3339, last)
	return when
}

// Commit returns the time of the last commit in dir, through the cache
// both front ends share; zero for a directory in no checkout, or one
// whose checkout has no commit.
func (g *Git) Commit(dir string) time.Time {
	return commits.read(dir, g.LastCommit)
}

// ValidURL reports whether url is something git clone accepts from a
// form: an https, ssh, git or file URL, or the scp-like user@host:path.
func (g *Git) ValidURL(url string) bool {
	url = strings.TrimSpace(url)
	if url == "" || strings.ContainsAny(url, " \t\n\r") || strings.HasPrefix(url, "-") {
		return false
	}
	for _, prefix := range []string{"https://", "http://", "ssh://", "git://", "file://"} {
		if strings.HasPrefix(url, prefix) {
			return true
		}
	}
	host, path, ok := strings.Cut(url, ":")
	return ok && strings.Contains(host, "@") && !strings.Contains(host, "/") && path != ""
}

// Clone clones url into dir, which must not exist, and returns git's
// output. A failed clone leaves nothing behind.
func (g *Git) Clone(ctx context.Context, url, dir, branch string) (string, error) {
	if !g.ValidURL(url) {
		return "", fmt.Errorf("%q is not a git URL", url)
	}
	if _, err := os.Stat(dir); err == nil {
		return "", fmt.Errorf("%s exists already", filepath.Base(dir))
	}
	args := []string{"clone", "--progress"}
	if branch = strings.TrimSpace(branch); branch != "" {
		if strings.HasPrefix(branch, "-") {
			return "", fmt.Errorf("%q is not a branch name", branch)
		}
		args = append(args, "--branch", branch)
	}
	args = append(args, "--", strings.TrimSpace(url), dir)

	var out bytes.Buffer
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	err := g.run(ctx, filepath.Dir(dir), &out, args...)
	output := strings.TrimSpace(out.String())
	if err != nil {
		os.RemoveAll(dir)
		if output == "" {
			output = err.Error()
		}
		return output, fmt.Errorf("git clone failed: %s", lastLine(output))
	}
	return output, nil
}

// Pull fast forwards a checkout, writing git's output to w.
func (g *Git) Pull(ctx context.Context, dir string, w io.Writer) error {
	if !g.IsRepo(dir) {
		return ErrNotRepo
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	return g.run(ctx, dir, w, "pull", "--ff-only", "--no-rebase")
}

// CommitPath stages rel and commits it with the message, as the author the
// editor's reader names, answering the commit and whether one was made. A
// path that holds no change makes no commit. The identity is task-ui's and
// the author the reader's, or task-ui when the reader is unnamed, as the
// artifact tree commits a file a user writes.
func (g *Git) CommitPath(ctx context.Context, dir, rel, message, author string) (string, bool, error) {
	if !g.IsRepo(dir) {
		return "", false, ErrNotRepo
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err := g.editor(ctx, dir, io.Discard, "add", "-A", "--", rel); err != nil {
		return "", false, err
	}
	staged, err := g.editorCapture(ctx, dir, "status", "--porcelain", "--", rel)
	if err != nil {
		return "", false, err
	}
	if staged == "" {
		return "", false, nil
	}
	if author == "" {
		author = "task-ui"
	}
	args := []string{"commit", "-q", "--author", author + " <" + author + "@task-ui>", "-m", message, "--", rel}
	if err := g.editor(ctx, dir, io.Discard, args...); err != nil {
		return "", false, err
	}
	commit, err := g.editorCapture(ctx, dir, "rev-parse", "HEAD")
	return commit, err == nil, err
}

// editor runs a git command of an edit in a checkout, with task-ui's fixed
// identity and none of the host's configuration: no user's own settings, no
// hooks, no signing and no pager, and a safe.directory that lets the server
// read a checkout it may not own.
func (g *Git) editor(ctx context.Context, dir string, w io.Writer, args ...string) error {
	cmd := g.editorCommand(ctx, dir, args...)
	cmd.Stdout, cmd.Stderr = w, w
	return cmd.Run()
}

// editorCapture returns what an edit's git command printed, its error text included.
func (g *Git) editorCapture(ctx context.Context, dir string, args ...string) (string, error) {
	var out bytes.Buffer
	run, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	err := g.editor(run, dir, &out, args...)
	return strings.TrimSpace(out.String()), err
}

func (g *Git) editorCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	full := append([]string{
		"-C", dir,
		"-c", "safe.directory=*",
		"-c", "user.name=task-ui",
		"-c", "user.email=task-ui@localhost",
		"-c", "commit.gpgsign=false",
		"-c", "core.hooksPath=/dev/null",
	}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_PAGER=cat",
	)
	return cmd
}

// Push sends the checkout's branch to its remote, with the key Keys hands
// out, and writes git's output to w.
func (g *Git) Push(ctx context.Context, dir string, w io.Writer) error {
	if !g.IsRepo(dir) {
		return ErrNotRepo
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	return g.run(ctx, dir, w, "push")
}

// Remove deletes a cloned folder. It refuses a folder that is not a
// checkout: the instance did not clone that folder, so it does not delete it.
func (g *Git) Remove(dir string) error {
	if !g.IsRepo(dir) {
		return ErrNotRepo
	}
	return os.RemoveAll(dir)
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
