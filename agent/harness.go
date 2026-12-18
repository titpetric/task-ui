package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// harness is the configured harness id, claude when none is set.
func (a *Agent) harness() string {
	if name := strings.TrimSpace(a.getenv("TASK_UI_HARNESS")); name != "" {
		return name
	}
	return "claude"
}

// harnessArgs reads the harness definition's command and arguments.
func (a *Agent) harnessArgs() (string, []string, error) {
	command := strings.TrimSpace(a.getenv("TASK_UI_HARNESS_COMMAND"))
	if command == "" {
		return "", nil, fmt.Errorf("harness %s has no command definition", a.harness())
	}
	args := []string{}
	if raw := strings.TrimSpace(a.getenv("TASK_UI_HARNESS_ARGS")); raw != "" {
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			return "", nil, fmt.Errorf("harness %s arguments are invalid", a.harness())
		}
	}
	return command, args, nil
}

// harnessProgram finds a configured command in the run's PATH.
func (a *Agent) harnessProgram(command string) (string, error) {
	if filepath.IsAbs(command) || strings.ContainsRune(command, os.PathSeparator) {
		return command, nil
	}
	for _, dir := range filepath.SplitList(a.getenv("PATH")) {
		if dir == "" {
			continue
		}
		path := filepath.Join(dir, command)
		if info, err := os.Stat(path); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return path, nil
		}
	}
	return "", fmt.Errorf("%s: %s not found in PATH", a.harness(), command)
}

// harnessCommand expands the definition's argument placeholders for a task.
func (a *Agent) harnessCommand(prompt, system, dir string) (string, []string, string, error) {
	command, args, err := a.harnessArgs()
	if err != nil {
		return "", nil, "", err
	}
	program, err := a.harnessProgram(command)
	if err != nil {
		return "", nil, "", err
	}
	model := a.getenv("TASK_UI_MODEL")
	if model == "" {
		model = a.getenv("OPENAI_MODEL")
	}
	raw := strings.Join(args, "\x00")
	text := prompt
	if system != "" && !strings.Contains(raw, "{system}") {
		text = system + "\n\n" + prompt
	}
	replacer := strings.NewReplacer("{prompt}", text, "{system}", system, "{model}", model, "{dir}", dir)
	out := make([]string, 0, len(args))
	usesPrompt := false
	for _, arg := range args {
		if strings.Contains(arg, "{prompt}") {
			usesPrompt = true
		}
		out = append(out, replacer.Replace(arg))
	}
	stdin := ""
	if !usesPrompt {
		stdin = text
	}
	return program, out, stdin, nil
}

// askHarness runs a configured generic harness CLI and streams its stdout to the reply.
func (a *Agent) askHarness(ctx context.Context, dir, prompt, system string, out io.Writer) error {
	program, args, stdin, err := a.harnessCommand(prompt, system, dir)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	cmd.Env = a.environ()
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	} else {
		cmd.Stdin = a.Stdin
	}
	cmd.Stderr = a.Stderr
	if out == nil {
		cmd.Stdout = a.Stdout
	} else if a.Stdout != nil {
		cmd.Stdout = io.MultiWriter(a.Stdout, out)
	} else {
		cmd.Stdout = out
	}
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

// shellHarness replaces the process with the configured harness CLI.
func (a *Agent) shellHarness(args []string) error {
	command, base, err := a.harnessArgs()
	if err != nil {
		return err
	}
	program, err := a.harnessProgram(command)
	if err != nil {
		return err
	}
	argv := append(append([]string{command}, base...), args...)
	return syscall.Exec(program, argv, a.environ())
}

// errNoHarness reports a live session requested for a harness without a stream-json protocol.
var errNoHarness = errors.New("live turns are supported by the claude harness only")
