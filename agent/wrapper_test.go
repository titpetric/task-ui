package agent

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A harness wrapper exports its endpoint and Claude environment, removes itself and execs the harness with its arguments.
func TestHarnessWrapper(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	program := filepath.Join(dir, "claude")
	body := `#!/bin/sh
printf '%s\n' "$@" > "$SEEN"
printf '%s|%s|%s|%s\n' "$ANTHROPIC_BASE_URL" "$OPENAI_API_KEY" "$CLAUDE_CONFIG_DIR" "$IS_SANDBOX" >> "$SEEN"
`
	assert.NoError(t, os.WriteFile(program, []byte(body), 0o755))
	config := filepath.Join(dir, "config")
	seen := filepath.Join(dir, "seen")
	a := &Agent{Env: []string{
		"TASK_UI_HARNESS=claude",
		"ANTHROPIC_BASE_URL=https://example.test/v1",
		"OPENAI_API_KEY=key",
		"TASK_UI_CLAUDE_CONFIG=" + config,
		"UNRELATED=secret",
	}}
	wrapper, cleanup, err := a.harnessWrapper(program)
	assert.NoError(t, err)
	defer cleanup()
	assert.Equal(t, "claude.sh", filepath.Base(wrapper))
	data, err := os.ReadFile(wrapper)
	assert.NoError(t, err)
	script := string(data)
	assert.Contains(t, script, "export ANTHROPIC_BASE_URL='https://example.test/v1'")
	assert.Contains(t, script, "export CLAUDE_CONFIG_DIR='"+config+"'")
	assert.Contains(t, script, "export IS_SANDBOX='1'")
	assert.Contains(t, script, "exec '"+program+"' \"$@\"")
	assert.NotContains(t, script, "UNRELATED")

	cmd := exec.Command(wrapper, "two words", "three")
	cmd.Env = append(os.Environ(), "SEEN="+seen)
	assert.NoError(t, cmd.Run())
	got, err := os.ReadFile(seen)
	assert.NoError(t, err)
	assert.Equal(t, "two words\nthree\nhttps://example.test/v1|key|"+config+"|1\n", string(got))
	_, err = os.Stat(wrapper)
	assert.True(t, os.IsNotExist(err))
}

// shellQuote wraps a value in quotes and escapes an embedded quote.
func TestShellQuote(t *testing.T) {
	t.Parallel()
	assert.Equal(t, `'plain'`, shellQuote("plain"))
	assert.Equal(t, `'it'\''s'`, shellQuote("it's"))
}

// wrapperKey selects the harness endpoint and model variables only.
func TestWrapperKey(t *testing.T) {
	t.Parallel()
	assert.Equal(t, true, wrapperKey("ANTHROPIC_BASE_URL"))
	assert.Equal(t, true, wrapperKey("OPENAI_MODEL"))
	assert.Equal(t, true, wrapperKey("CLAUDE_CONFIG_DIR"))
	assert.Equal(t, true, wrapperKey("TASK_UI_MODEL"))
	assert.Equal(t, false, wrapperKey("TASK_UI_PROMPT"))
	assert.Equal(t, false, wrapperKey("UNRELATED"))
}
