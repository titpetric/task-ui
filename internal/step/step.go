// Package step runs a command with its output in the run's log and its result in the run's state.
package step

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// tailLines is how many lines of a failed step's log a caller shows.
const tailLines = 40

// State is what a run has done: the same record a later session reads to resume.
type State struct {
	Run     string   `json:"run"`
	Updated string   `json:"updated"`
	Steps   []Record `json:"steps"`
}

// Record is one step of a run: the command, its exit code, the log and when it ran.
type Record struct {
	Step      string `json:"step"`
	Command   string `json:"command"`
	Exit      int    `json:"exit"`
	Log       string `json:"log"`
	StartedAt string `json:"started_at"`
	EndedAt   string `json:"ended_at"`
}

// Report is what a caller prints for a step: its exit code, its log and, for a failure, the end of the output.
type Report struct {
	Command string
	Exit    int
	Log     string
	Tail    string
}

// Run executes argv with stdout and stderr in the log of step name, records the result in the state of run, and answers the report.
func Run(ctx context.Context, home, run, name string, argv []string) (Report, error) {
	if len(argv) == 0 {
		return Report{}, errors.New("a command is needed")
	}
	run, name = clean(run), clean(name)
	if run == "" {
		run = "session"
	}
	statePath, logDir := Paths(home, run)
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return Report{}, err
	}
	if err := os.MkdirAll(filepath.Dir(statePath), 0o755); err != nil {
		return Report{}, err
	}
	state := load(statePath, run)
	if name == "" {
		name = fmt.Sprintf("step-%02d", len(state.Steps)+1)
	}
	logPath := filepath.Join(logDir, name+".log")
	logFile, err := os.Create(logPath)
	if err != nil {
		return Report{}, err
	}
	command := strings.Join(argv, " ")
	started := time.Now().UTC()
	fmt.Fprintf(logFile, "$ %s\n\n", command)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	waitErr := cmd.Run()
	closeErr := logFile.Close()
	exit := 0
	var exitErr *exec.ExitError
	switch {
	case errors.As(waitErr, &exitErr):
		exit = exitErr.ExitCode()
	case waitErr != nil:
		return Report{}, waitErr
	}
	record := Record{
		Step: name, Command: command, Exit: exit, Log: logPath,
		StartedAt: started.Format(time.RFC3339), EndedAt: time.Now().UTC().Format(time.RFC3339),
	}
	state.Steps = append(state.Steps, record)
	state.Updated = record.EndedAt
	if err := write(statePath, state); err != nil {
		return Report{}, err
	}
	report := Report{Command: command, Exit: exit, Log: logPath}
	if exit != 0 {
		report.Tail = tail(logPath)
	}
	if drop := errors.Join(waitErr, closeErr); drop != nil && exit == 0 {
		return report, drop
	}
	return report, waitErr
}

// Paths returns the state file and the log directory of a run under home.
func Paths(home, run string) (string, string) {
	return filepath.Join(home, "state", "session", run+".json"), filepath.Join(home, "logs", run)
}

// load returns the state at path, a new one when the file is not there or does not parse.
func load(path, run string) State {
	state := State{Run: run}
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &state) != nil {
		return State{Run: run}
	}
	return state
}

// write writes the state to path as JSON.
func write(path string, state State) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// tail returns the last tailLines lines of the file at path.
func tail(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > tailLines {
		lines = lines[len(lines)-tailLines:]
	}
	return strings.Join(lines, "\n")
}

// clean returns a run or step name safe for a filename, "" for nothing left.
func clean(name string) string {
	var out strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			out.WriteRune(r)
		default:
			out.WriteByte('-')
		}
	}
	return strings.Trim(out.String(), ".-")
}
