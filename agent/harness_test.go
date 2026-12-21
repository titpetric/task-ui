package agent

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// The generic harness replaces the prompt, system and model placeholders.
func TestHarnessCommand(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "mockcli")
	assert.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755))
	a := &Agent{Env: []string{
		"PATH=" + dir,
		"TASK_UI_HARNESS=mockcli",
		"TASK_UI_HARNESS_COMMAND=mockcli",
		`TASK_UI_HARNESS_ARGS=["run","{prompt}","{model}"]`,
		"TASK_UI_MODEL=allowed",
	}}
	program, args, stdin, err := a.harnessCommand("do it", "system text", dir)
	assert.NoError(t, err)
	assert.Equal(t, path, program)
	assert.Equal(t, []string{"run", "system text\n\ndo it", "allowed"}, args)
	assert.Equal(t, "", stdin)

	a.Env[3] = `TASK_UI_HARNESS_ARGS=["{system}","{model}"]`
	_, args, stdin, err = a.harnessCommand("do it", "system text", dir)
	assert.NoError(t, err)
	assert.Equal(t, []string{"system text", "allowed"}, args)
	assert.Equal(t, "do it", stdin)
}

// Claude runs ignore project settings so a checkout cannot replace the proxy or model environment.
func TestClaudeArgs(t *testing.T) {
	t.Parallel()
	a := &Agent{}
	assert.Equal(t, []string{"--setting-sources", "user", "--dangerously-skip-permissions"}, a.claudeArgs())
	a.Env = []string{`TASK_UI_HARNESS_ARGS=["--dangerously-skip-permissions","--model","x"]`}
	assert.Equal(t, []string{"--setting-sources", "user", "--dangerously-skip-permissions", "--model", "x"}, a.claudeArgs())
}

// A thread's harness start and resume flags are inserted before the prompt with its session and thread.
func TestHarnessCommandSessionArgs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "mockcli")
	assert.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755))
	a := &Agent{Env: []string{
		"PATH=" + dir,
		"TASK_UI_HARNESS=mockcli",
		"TASK_UI_HARNESS_COMMAND=mockcli",
		`TASK_UI_HARNESS_ARGS=["run","{prompt}"]`,
		`TASK_UI_HARNESS_START_ARGS=["--title","{thread}","--session-id","{session}"]`,
		`TASK_UI_HARNESS_RESUME_ARGS=["--resume","{session}"]`,
		"TASK_UI_CLAUDE_SESSION=session-1",
		"TASK_UI_LIVE_THREAD=thread-1",
	}}
	program, args, _, err := a.harnessCommand("do it", "", dir)
	assert.NoError(t, err)
	assert.Equal(t, path, program)
	assert.Equal(t, []string{"run", "--title", "thread-1", "--session-id", "session-1", "do it"}, args)

	a.Env = append(a.Env, "TASK_UI_CLAUDE_RESUME=1")
	_, args, _, err = a.harnessCommand("do it", "", dir)
	assert.NoError(t, err)
	assert.Equal(t, []string{"run", "--resume", "session-1", "do it"}, args)
}

// OpenCode's JSON events become the reply text and its session ID is written to the capture file.
func TestOpenCodeHarness(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "opencode")
	body := `#!/bin/sh
printf '%s\n' "$@" > "$TASK_UI_HARNESS_SESSION_FILE.args"
printf '%s\n' '{"type":"step_start","sessionID":"ses_test"}'
printf '%s\n' '{"type":"text","sessionID":"ses_test","part":{"type":"text","text":"hello from opencode"}}'
`
	assert.NoError(t, os.WriteFile(path, []byte(body), 0o755))
	sessionFile := filepath.Join(dir, "session")
	a := &Agent{
		Env: []string{
			"PATH=" + dir,
			"TASK_UI_HARNESS=opencode",
			"TASK_UI_HARNESS_COMMAND=opencode",
			`TASK_UI_HARNESS_ARGS=["run","--auto","--format","json","{prompt}"]`,
			"TASK_UI_HARNESS_SESSION_FILE=" + sessionFile,
		},
		Stdout: io.Discard,
		Stderr: io.Discard,
	}
	var reply strings.Builder
	assert.NoError(t, a.askHarness(context.Background(), dir, "do it", "", &reply))
	assert.Equal(t, "hello from opencode\n", reply.String())
	data, err := os.ReadFile(sessionFile)
	assert.NoError(t, err)
	assert.Equal(t, "ses_test", string(data))
	args, err := os.ReadFile(sessionFile + ".args")
	assert.NoError(t, err)
	assert.Contains(t, string(args), "--auto")
	assert.Contains(t, string(args), "--format")
}
