package agent

import (
	"bufio"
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

	"github.com/titpetric/task-ui/internal/claudesession"
)

// harness is the configured harness id, claude when none is set.
func (a *Agent) harness() string {
	if name := strings.TrimSpace(a.getenv("TASK_UI_HARNESS")); name != "" {
		return name
	}
	return "claude"
}

// harnessJSONArgs decodes a JSON string array from the environment.
func (a *Agent) harnessJSONArgs(name string) []string {
	raw := strings.TrimSpace(a.getenv(name))
	if raw == "" {
		return nil
	}
	args := []string{}
	if json.Unmarshal([]byte(raw), &args) != nil {
		return nil
	}
	return args
}

// claudeArgs returns the configured Claude arguments, falling back to the default safe flag; project settings stay out of the run's environment.
func (a *Agent) claudeArgs() []string {
	args := []string{"--dangerously-skip-permissions"}
	if strings.TrimSpace(a.getenv("TASK_UI_HARNESS_ARGS")) != "" {
		args = a.harnessJSONArgs("TASK_UI_HARNESS_ARGS")
	}
	return append([]string{"--setting-sources", "user"}, args...)
}

// harnessThread returns the live or prompt thread ID.
func (a *Agent) harnessThread() string {
	if id := a.getenv("TASK_UI_LIVE_THREAD"); id != "" {
		return id
	}
	return a.getenv("TASK_UI_PROMPT_THREAD")
}

// harnessSessionValue returns the session ID as the harness CLI takes it.
func (a *Agent) harnessSessionValue(session string) string {
	if session == "" {
		return ""
	}
	if a.harness() == "claude" {
		return claudesession.UUID(session)
	}
	return session
}

// harnessSessionArgs returns the expanded start or resume session flags.
func (a *Agent) harnessSessionArgs(resume bool) []string {
	session := a.getenv("TASK_UI_CLAUDE_SESSION")
	if session == "" {
		return nil
	}
	name := "TASK_UI_HARNESS_START_ARGS"
	if resume {
		name = "TASK_UI_HARNESS_RESUME_ARGS"
	}
	args := a.harnessJSONArgs(name)
	if len(args) == 0 {
		if a.harness() != "claude" {
			return nil
		}
		args = []string{"--session-id", "{session}"}
		if resume {
			args = []string{"--resume", "{session}"}
		}
	}
	replacer := strings.NewReplacer("{session}", a.harnessSessionValue(session), "{thread}", a.harnessThread())
	out := make([]string, 0, len(args))
	for _, arg := range args {
		out = append(out, replacer.Replace(arg))
	}
	return out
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
	session := a.getenv("TASK_UI_CLAUDE_SESSION")
	sessionArgs := a.harnessSessionArgs(a.getenv("TASK_UI_CLAUDE_RESUME") != "")
	raw := strings.Join(args, "\x00")
	text := prompt
	if system != "" && !strings.Contains(raw, "{system}") {
		text = system + "\n\n" + prompt
	}
	replacer := strings.NewReplacer("{prompt}", text, "{system}", system, "{model}", model, "{dir}", dir, "{session}", a.harnessSessionValue(session), "{thread}", a.harnessThread())
	out := make([]string, 0, len(args)+len(sessionArgs))
	usesPrompt := false
	inserted := false
	for _, arg := range args {
		if strings.Contains(arg, "{prompt}") {
			usesPrompt = true
			if len(sessionArgs) > 0 && !inserted {
				out = append(out, sessionArgs...)
				inserted = true
			}
		}
		out = append(out, replacer.Replace(arg))
	}
	if len(sessionArgs) > 0 && !inserted {
		out = append(out, sessionArgs...)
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
	wrapper, cleanup, err := a.harnessWrapper(program)
	if err != nil {
		return err
	}
	defer cleanup()
	cmd := exec.CommandContext(ctx, wrapper, args...)
	cmd.Dir = dir
	cmd.Env = a.environ()
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	} else {
		cmd.Stdin = a.Stdin
	}
	cmd.Stderr = a.Stderr
	if a.harness() == "opencode" {
		return a.runOpenCode(cmd, out)
	}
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

// opencodeEvent is one JSON event the opencode CLI writes.
type opencodeEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionID"`
	Part      struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"part"`
	Error json.RawMessage `json:"error"`
}

// isEvent reports whether the JSON object is an opencode event.
func (e opencodeEvent) isEvent() bool {
	switch e.Type {
	case "text", "reasoning", "tool_use", "step_start", "step_finish", "error":
		return true
	}
	return e.SessionID != ""
}

// opencodeError reads the message of an opencode error event.
func opencodeError(raw json.RawMessage) string {
	var object struct {
		Data struct {
			Message string `json:"message"`
		} `json:"data"`
		Message string `json:"message"`
		Name    string `json:"name"`
	}
	if json.Unmarshal(raw, &object) == nil {
		if object.Data.Message != "" {
			return object.Data.Message
		}
		if object.Message != "" {
			return object.Message
		}
		if object.Name != "" {
			return object.Name
		}
	}
	return strings.TrimSpace(string(raw))
}

// saveSession records a harness-assigned session ID for the live session manager.
func (a *Agent) saveSession(id string) {
	path := a.getenv("TASK_UI_HARNESS_SESSION_FILE")
	if path == "" || id == "" {
		return
	}
	_ = os.WriteFile(path, []byte(id), 0o600)
}

// runOpenCode reads opencode's JSON events, keeps the reply text and captures its session ID.
func (a *Agent) runOpenCode(cmd *exec.Cmd, out io.Writer) error {
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	raw := io.Writer(io.Discard)
	if a.Stdout != nil {
		raw = a.Stdout
	}
	if out != nil {
		if a.Stdout != nil {
			raw = io.MultiWriter(a.Stdout, out)
		} else {
			raw = out
		}
	}
	lines := bufio.NewScanner(pipe)
	lines.Buffer(make([]byte, 0, 64<<10), 16<<20)
	var text strings.Builder
	eventError := ""
	jsonSeen := false
	for lines.Scan() {
		line := lines.Bytes()
		var event opencodeEvent
		if json.Unmarshal(line, &event) == nil && event.isEvent() {
			jsonSeen = true
			if event.SessionID != "" {
				a.saveSession(event.SessionID)
			}
			if event.Type == "text" && event.Part.Text != "" {
				if text.Len() > 0 {
					text.WriteString("\n")
				}
				text.WriteString(event.Part.Text)
			}
			if event.Type == "error" {
				eventError = opencodeError(event.Error)
			}
			continue
		}
		if !jsonSeen {
			fmt.Fprintln(raw, string(line))
		}
	}
	if err := lines.Err(); err != nil {
		_ = cmd.Wait()
		return err
	}
	if err := cmd.Wait(); err != nil {
		return err
	}
	if eventError != "" {
		return fmt.Errorf("%s", eventError)
	}
	if jsonSeen {
		body := strings.TrimSpace(text.String())
		if body != "" {
			if out != nil {
				fmt.Fprintln(out, body)
			}
			if a.Stdout != nil {
				fmt.Fprintln(a.Stdout, body)
			}
		}
	}
	return nil
}

// errNoLiveHarness reports a live stream-json session requested for a non-Claude harness.
var errNoLiveHarness = errors.New("live stream-json sessions are supported by the claude harness only")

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
	wrapper, cleanup, err := a.harnessWrapper(program)
	if err != nil {
		return err
	}
	defer cleanup()
	argv := append(append([]string{command}, base...), args...)
	return syscall.Exec(wrapper, argv, a.environ())
}
