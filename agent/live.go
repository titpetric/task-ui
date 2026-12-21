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
)

// Live keeps one Claude Code session open, one turn per stream-json line on stdin.
func (a *Agent) Live(ctx context.Context) error {
	dir := a.getenv("TASK_UI_LIVE_DIR")
	if dir == "" {
		dir = a.getenv("TASK_UI_HOME")
	}
	if dir == "" {
		dir = a.getenv("TASK_UI_WORKSPACE_DIR")
	}
	if dir == "" {
		return errors.New("TASK_UI_LIVE_DIR or TASK_UI_WORKSPACE_DIR: this job runs in a folder or a workspace")
	}
	if a.harness() != "claude" {
		return errNoLiveHarness
	}
	if !a.signedIn() {
		return errNoToken
	}
	path, err := a.claudePath()
	if err != nil {
		return err
	}
	wrapper, cleanup, err := a.harnessWrapper(path)
	if err != nil {
		return err
	}
	defer cleanup()
	args := append([]string{"-p"}, a.claudeArgs()...)
	args = append(args, "--input-format", "stream-json", "--output-format", "stream-json", "--verbose")
	args = append(args, a.homeArgs(dir)...)
	args = append(args, a.sessionArgs()...)
	if config := a.getenv("TASK_UI_MCP_CONFIG"); config != "" {
		args = append(args, "--mcp-config", config)
	}
	if prompt := a.liveSystem(); prompt != "" {
		args = append(args, "--append-system-prompt", prompt)
	}
	cmd := exec.CommandContext(ctx, wrapper, args...)
	cmd.Dir = dir
	cmd.Env = a.environ()
	cmd.Stderr = a.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	transcript, err := openTranscript(a.getenv("TASK_UI_TRANSCRIPT"))
	if err != nil {
		return err
	}
	defer transcript.close()
	if config := a.getenv("TASK_UI_CLAUDE_CONFIG"); config != "" {
		if err := os.MkdirAll(config, 0o700); err != nil {
			return err
		}
	}
	if err := cmd.Start(); err != nil {
		transcript.error(err.Error())
		return err
	}
	transcript.status("Starting", "starting", "")
	go func() {
		_, _ = io.Copy(stdin, a.Stdin)
		_ = stdin.Close()
	}()
	streamLiveTo(stdout, a.Stdout, transcript)
	err = cmd.Wait()
	_ = stdin.Close()
	if err != nil {
		transcript.error(err.Error())
	}
	return err
}

// liveSystem names the thread the session answers, with the context every run gets.
func (a *Agent) liveSystem() string {
	thread := a.getenv("TASK_UI_LIVE_THREAD")
	line := ""
	if thread != "" {
		line = "task-ui keeps this Claude Code session open for thread " + thread + ". Each message on stdin is a turn; your final message of the turn is the reply, in markdown. " +
			"A file for this thread goes under $TASK_UI_ARTIFACTS/threads/" + thread + "/; a tool other threads reuse goes under $TASK_UI_ARTIFACTS/tools/."
	}
	return system(line, a.getenv("TASK_UI_PROMPT_INSTRUCTIONS"), a.context(), a.getenv("TASK_UI_AGENT_PROMPT"))
}

// streamLiveTo relays each event to out and records it, until Claude closes the stream.
func streamLiveTo(r io.Reader, out io.Writer, transcript *transcript) {
	if out == nil {
		out = io.Discard
	}
	lines := bufio.NewScanner(r)
	lines.Buffer(make([]byte, 0, 64<<10), 16<<20)
	for lines.Scan() {
		line := lines.Bytes()
		fmt.Fprintln(out, string(line))
		var event claudeEvent
		if json.Unmarshal(line, &event) != nil {
			continue
		}
		switch event.Type {
		case "system":
			if event.Subtype == "init" {
				transcript.system(event)
			}
		case "assistant":
			for block, content := range event.Message.Content {
				switch content.Type {
				case "text":
					transcript.text(content.Text, event.Message.ID, block)
					transcript.status("Writing", "writing", "")
				case "thinking":
					transcript.thinking(content.Thinking)
					transcript.status("Thinking", "thinking", "")
				case "tool_use":
					transcript.toolUse(content.Name, content.ID, content.Input)
					transcript.status("Running "+content.Name, "tool", content.Name)
				}
			}
		case "user":
			for _, content := range event.Message.Content {
				if content.Type == "tool_result" {
					transcript.toolResult(content.ToolUseID, toolResultText(content.Content), content.IsError)
				}
			}
		case "result":
			transcript.result(event)
			transcript.status("Finished", "done", "")
		}
	}
	if err := lines.Err(); err != nil {
		transcript.error(err.Error())
	}
}
