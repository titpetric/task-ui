package note

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/claudesession"
)

// liveProcess is one thread's Claude process and the turn it answers.
type liveProcess struct {
	threadID string
	root     *model.Note
	userID   string
	userName string
	session  string
	folder   string
	dir      string
	cmd      interface{ Wait() error }
	stdin    io.WriteCloser
	cleanup  func()
	wake      chan struct{}
	done      chan struct{}
	stopOnce  sync.Once
	watchOnce sync.Once
	watch     func()
	pgid      int
	ownGroup  bool
	grace     time.Duration
	endReason string
	mu        sync.Mutex
	current   *model.LiveTurn
	answer    *model.Note
	runID     string
	seq       int64
	last      time.Time
	resumed   bool
}

// liveEvent is the part of a stream-json line a live turn reads.
type liveEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`
	Message struct {
		ID      string `json:"id"`
		Content []struct {
			Type      string          `json:"type"`
			Text      string          `json:"text"`
			Thinking  string          `json:"thinking"`
			Name      string          `json:"name"`
			ID        string          `json:"id"`
			Input     json.RawMessage `json:"input"`
			Content   json.RawMessage `json:"content"`
			ToolUseID string          `json:"tool_use_id"`
			IsError   bool            `json:"is_error"`
		} `json:"content"`
	} `json:"message"`
	Result       string                    `json:"result"`
	IsError      bool                      `json:"is_error"`
	DurationMS   int64                     `json:"duration_ms"`
	NumTurns     int                       `json:"num_turns"`
	Model        string                    `json:"model"`
	SessionID    string                    `json:"session_id"`
	Usage        liveUsage                 `json:"usage"`
	ModelUsage   map[string]liveModelUsage `json:"modelUsage"`
	TotalCostUSD float64                   `json:"total_cost_usd"`
}

// liveUsage holds one request's token counts.
type liveUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
}

// liveModelUsage holds one model's totals over a turn.
type liveModelUsage struct {
	InputTokens              int     `json:"inputTokens"`
	OutputTokens             int     `json:"outputTokens"`
	CacheReadInputTokens     int     `json:"cacheReadInputTokens"`
	CacheCreationInputTokens int     `json:"cacheCreationInputTokens"`
	CostUSD                  float64 `json:"costUSD"`
}

// send writes a queued turn to the process, one at a time.
func (l *LiveSessions) send(proc *liveProcess) {
	for {
		select {
		case <-proc.done:
			return
		case <-proc.wake:
		}
		proc.mu.Lock()
		busy := proc.current != nil
		proc.mu.Unlock()
		if busy {
			continue
		}
		turn, err := l.store.NextQueued(context.Background(), proc.threadID)
		if err != nil {
			continue
		}
		answer, err := l.board.Notes.Get(context.Background(), turn.AnswerID)
		if err != nil {
			_ = l.store.Failed(context.Background(), turn.ID, "the reply is not there")
			l.wake(proc)
			continue
		}
		question, err := l.board.Notes.Get(context.Background(), turn.QuestionID)
		if err != nil {
			_ = l.store.Failed(context.Background(), turn.ID, "the question is not there")
			l.wake(proc)
			continue
		}
		proc.mu.Lock()
		proc.current, proc.answer, proc.runID, proc.seq = turn, answer, answer.RunID, 0
		proc.last = time.Now()
		proc.mu.Unlock()
		l.begin(answer, proc)
		line, _ := json.Marshal(liveInput{Type: "user", Message: liveMessage{Role: "user", Content: l.prompt(question)}, UUID: claudesession.UUID(turn.ID)})
		if _, err := proc.stdin.Write(append(line, '\n')); err != nil {
			l.endTurn(proc, turn, "The live session could not take the turn: "+err.Error(), false)
			continue
		}
		_ = l.store.Turn(context.Background(), turn.ID)
		_ = l.store.Touch(context.Background(), proc.threadID)
	}
}

// prompt is the text a turn sends: the question, the session holding the thread.
func (l *LiveSessions) prompt(question *model.Note) string {
	return question.UserName + ":\n" + question.Body
}

// begin creates the run row of a turn and publishes it.
func (l *LiveSessions) begin(answer *model.Note, proc *liveProcess) {
	ctx := context.Background()
	if l.board.Runs == nil {
		return
	}
	if err := l.board.Runs.Create(ctx, procRun(answer, proc)); err != nil {
		slog.Warn("live run not made", "run", answer.RunID, "err", err)
		return
	}
	if err := l.board.Notes.SetState(ctx, answer.ParentID, model.NoteWorking, answer.RunID); err != nil {
		slog.Warn("note state not saved", "note", answer.ParentID, "err", err)
	}
}

// procRun returns the row of a live turn's run.
func procRun(answer *model.Note, proc *liveProcess) *model.Run {
	return &model.Run{
		ID: answer.RunID, Folder: proc.folder, Job: model.PromptJob, UserID: proc.userID, UserName: proc.userName,
		State: model.StateRunning, TermCols: 120, TermRows: 30, ClaudeSession: proc.session,
		Dir: proc.dir,
	}
}

// read parses what Claude writes and answers the turn on a result.
func (l *LiveSessions) read(r io.Reader, proc *liveProcess) {
	lines := bufio.NewScanner(r)
	lines.Buffer(make([]byte, 0, 64<<10), 16<<20)
	for lines.Scan() {
		var event liveEvent
		if json.Unmarshal(lines.Bytes(), &event) != nil {
			continue
		}
		proc.mu.Lock()
		turn := proc.current
		proc.seq++
		seq := proc.seq
		if body, state, tool := liveStatus(event); state != "" {
			proc.seq++
			l.keepStatus(proc, body, state, tool, proc.seq)
		}
		l.keep(proc, event, seq)
		proc.mu.Unlock()
		if event.Type == "result" && turn != nil {
			l.endTurn(proc, turn, event.Result, event.IsError)
		}
	}
	proc.stopWatch()
	_ = proc.cmd.Wait()
	proc.mu.Lock()
	cut, reason := proc.current, proc.endReason
	closing := l.closing.Load()
	proc.mu.Unlock()
	if cut != nil && !closing {
		if reason == "" {
			reason = "The live session stopped before it answered."
		}
		l.endTurn(proc, cut, reason, true)
	}
	_ = l.store.Idle(context.Background(), proc.threadID)
	close(proc.done)
	proc.cleanup()
	l.forget(proc)
}

// keep records one event of a turn for the thread pane.
func (l *LiveSessions) keep(proc *liveProcess, event liveEvent, seq int64) {
	turn := proc.current
	if turn == nil || l.board.NoteEvents == nil {
		return
	}
	kind, body, toolID, data := liveRecord(event)
	if kind == "" {
		return
	}
	e := &model.NoteEvent{
		NoteID: proc.threadID, RunID: proc.runID, QuestionID: turn.QuestionID,
		Seq: seq, Kind: kind, Body: body, ToolID: toolID, Data: data,
	}
	if err := l.board.NoteEvents.Append(context.Background(), e); err != nil {
		return
	}
	if l.board.Events != nil {
		l.board.Events.Publish(ThreadTopic(proc.threadID), "event", EventOf(e))
	}
}

// keepStatus records what Claude is doing now.
func (l *LiveSessions) keepStatus(proc *liveProcess, body, state, tool string, seq int64) {
	turn := proc.current
	if turn == nil || l.board.NoteEvents == nil {
		return
	}
	data, _ := json.Marshal(map[string]string{"state": state, "tool": tool})
	e := &model.NoteEvent{
		NoteID: proc.threadID, RunID: proc.runID, QuestionID: turn.QuestionID,
		Seq: seq, Kind: "status", Body: body, Data: string(data),
	}
	if err := l.board.NoteEvents.Append(context.Background(), e); err != nil {
		return
	}
	if l.board.Events != nil {
		l.board.Events.Publish(ThreadTopic(proc.threadID), "event", EventOf(e))
	}
}

// liveStatus returns the line an event shows as Claude's state.
func liveStatus(event liveEvent) (body, state, tool string) {
	switch event.Type {
	case "assistant":
		for _, content := range event.Message.Content {
			switch content.Type {
			case "text":
				return "Writing", "writing", ""
			case "thinking":
				return "Thinking", "thinking", ""
			case "tool_use":
				return "Running " + content.Name, "tool", content.Name
			}
		}
	case "result":
		return "Finished", "done", ""
	}
	return "", "", ""
}

// liveRecord returns the transcript record of a Claude event, empty when the event is ignored.
func liveRecord(event liveEvent) (kind, body, toolID, data string) {
	switch event.Type {
	case "system":
		if event.Subtype != "init" {
			return "", "", "", ""
		}
		d, _ := json.Marshal(map[string]any{"subtype": event.Subtype, "model": event.Model, "session": event.SessionID})
		return "system", "", "", string(d)
	case "assistant":
		for _, content := range event.Message.Content {
			switch content.Type {
			case "text":
				d, _ := json.Marshal(map[string]any{"message_id": event.Message.ID})
				return "text", strings.TrimSpace(content.Text), "", string(d)
			case "tool_use":
				d, _ := json.Marshal(map[string]any{"name": content.Name})
				return "tool_use", "", content.ID, string(d)
			case "thinking":
				return "thinking", content.Thinking, "", "{}"
			}
		}
	case "user":
		for _, content := range event.Message.Content {
			if content.Type == "tool_result" {
				d, _ := json.Marshal(map[string]any{"is_error": content.IsError})
				return "tool_result", string(content.Content), content.ToolUseID, string(d)
			}
		}
	case "result":
		input, output, cached, created, cost := liveUsageOf(event)
		d, _ := json.Marshal(map[string]any{
			"subtype": event.Subtype, "is_error": event.IsError,
			"duration_ms": event.DurationMS, "num_turns": event.NumTurns,
			"input_tokens": input, "output_tokens": output,
			"cache_read_input_tokens": cached, "cache_creation_input_tokens": created,
			"cost_usd": cost,
		})
		return "result", event.Result, "", string(d)
	}
	return "", "", "", ""
}

// liveUsageOf sums what a turn read and wrote, the way a run's transcript records it.
func liveUsageOf(event liveEvent) (input, output, cached, created int, cost float64) {
	input, output = event.Usage.InputTokens, event.Usage.OutputTokens
	cached, created = event.Usage.CacheReadInputTokens, event.Usage.CacheCreationInputTokens
	cost = event.TotalCostUSD

	if len(event.ModelUsage) == 0 {
		return input, output, cached, created, cost
	}

	input, output, cached, created, cost = 0, 0, 0, 0, 0
	for _, model := range event.ModelUsage {
		input += model.InputTokens
		output += model.OutputTokens
		cached += model.CacheReadInputTokens
		created += model.CacheCreationInputTokens
		cost += model.CostUSD
	}
	if event.TotalCostUSD > 0 {
		cost = event.TotalCostUSD
	}

	return input, output, cached, created, cost
}

// endTurn answers a turn, finishes its run and settles the thread.
func (l *LiveSessions) endTurn(proc *liveProcess, turn *model.LiveTurn, body string, failed bool) {
	ctx := context.Background()
	proc.mu.Lock()
	answer := proc.answer
	runID := proc.runID
	// The process outlives the turn that started it, so its thread note is
	// the one from that turn. Read it with the run this turn answers, or the
	// answer would carry the first turn's run and the pane would show its
	// work in place of the turn's own.
	root := *proc.root
	proc.current, proc.answer, proc.runID = nil, nil, ""
	proc.last = time.Now()
	proc.mu.Unlock()
	if runID != "" {
		root.RunID = runID
	}
	state := model.NoteDone
	if failed || strings.TrimSpace(body) == "" {
		state = model.NoteFailed
		if strings.TrimSpace(body) == "" {
			body = "The live session ended without a reply."
		}
	}
	if l.board.Runs != nil {
		if run, err := l.board.Runs.Get(ctx, runID); err == nil {
			run.State = model.StateOK
			if state == model.NoteFailed {
				run.State = model.StateFailed
			}
			_ = l.board.Runs.Finish(ctx, run)
			l.board.Runner.SaveArtifacts(ctx, run)
		}
	}
	if answer != nil {
		l.board.finish(ctx, &root, state, body, answer)
	}
	if err := l.store.Answered(ctx, turn.ID, "", ""); err != nil {
		_ = l.store.Failed(ctx, turn.ID, "the turn ended")
	}
	l.wake(proc)
}

// signalGroup sends sig to the process group, never the server's.
func (p *liveProcess) signalGroup(sig syscall.Signal) {
	if p.ownGroup && p.pgid > 1 {
		_ = syscall.Kill(-p.pgid, sig)
	}
}

// stopWatch stops the memory watcher once.
func (p *liveProcess) stopWatch() {
	p.watchOnce.Do(func() {
		if p.watch != nil {
			p.watch()
		}
	})
}

// stopGroup closes stdin and signals the group once, without waiting.
func (p *liveProcess) stopGroup(reason string) {
	p.stopOnce.Do(func() {
		if reason != "" {
			p.mu.Lock()
			p.endReason = reason
			p.mu.Unlock()
		}
		p.stopWatch()
		_ = p.stdin.Close()
		p.signalGroup(syscall.SIGHUP)
		p.signalGroup(syscall.SIGTERM)
		go func() {
			select {
			case <-p.done:
			case <-time.After(p.grace):
				p.signalGroup(syscall.SIGKILL)
			}
		}()
	})
}

// shutdown stops the process and waits for it within a bounded time.
func (p *liveProcess) shutdown() {
	p.stopGroup("")
	select {
	case <-p.done:
	case <-time.After(p.grace):
		p.signalGroup(syscall.SIGKILL)
		select {
		case <-p.done:
		case <-time.After(time.Second):
		}
	}
}

// liveInput is the stream-json line a turn sends.
type liveInput struct {
	Type            string      `json:"type"`
	Message         liveMessage `json:"message"`
	ParentToolUseID any         `json:"parent_tool_use_id"`
	UUID            string      `json:"uuid"`
}

// liveMessage is the message of a turn.
type liveMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
