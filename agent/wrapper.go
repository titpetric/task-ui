package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var wrapperHarnessID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// harnessWrapper writes a run's wrapper script that exports the harness environment and execs program.
func (a *Agent) harnessWrapper(program string) (string, func(), error) {
	name := a.harness()
	if !wrapperHarnessID.MatchString(name) {
		name = "harness"
	}
	dir, err := os.MkdirTemp("", "task-ui-harness-*")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	path := filepath.Join(dir, name+".sh")
	if err := os.WriteFile(path, []byte(wrapperScript(program, a.environ())), 0o700); err != nil {
		cleanup()
		return "", nil, err
	}
	return path, cleanup, nil
}

// wrapperScript returns the shell script that exports the harness environment and execs program.
func wrapperScript(program string, env []string) string {
	values := map[string]string{}
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if ok && wrapperKey(key) {
			values[key] = value
		}
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var script strings.Builder
	script.WriteString("#!/bin/sh\n")
	for _, key := range keys {
		fmt.Fprintf(&script, "export %s=%s\n", key, shellQuote(values[key]))
	}
	script.WriteString("rm -f \"$0\"\n")
	script.WriteString("rmdir \"$(dirname \"$0\")\" 2>/dev/null || true\n")
	fmt.Fprintf(&script, "exec %s \"$@\"\n", shellQuote(program))
	return script.String()
}

// wrapperKey reports whether name is part of a harness's endpoint or model environment.
func wrapperKey(name string) bool {
	switch name {
	case "IS_SANDBOX", "TASK_UI_HARNESS", "TASK_UI_MODEL":
		return true
	}
	for _, prefix := range []string{"ANTHROPIC_", "CLAUDE_", "OPENAI_", "OPENROUTER_"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// shellQuote returns value as a single-quoted shell word.
func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
