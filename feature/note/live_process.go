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
	"github.com/titpetric/task-ui/runner"
)

// liveProcess is one thread's Claude process, or a harness turn worker, and the turn it answers.
type liveProcess struct {
	threadID    string
	root        *model.Note
	userID      string
	userName    string
	session     string
	folder      string
	dir         string
	harness     bool
	harnessName string
	ctx         context.Context
	request     runner.Request
	stopCh      chan struct{}
	cancel      context.CancelFunc
	cmd         interface{ Wait() error }
	stdin       io.WriteCloser
	cleanup     func()
	wake        chan struct{}
	done        chan struct{}
	stopOnce    sync.Once
	watchOnce   sync.Once
	watch       func()
	pgid        int
	ownGroup    bool
	grace       time.Duration
	endReason   string
	mu          sync.Mutex
	current     *model.LiveTurn
	answer      *model.Note
	runID       string
	seq         int64
	last        time.Time
	resumed     bool
	retried     bool
}

// send writes a queued turn to the process, one at a time.
func (l *LiveSessions) send(proc *liveProcess) {
	for {
		select {
		case <-proc.done:
			return
		case <-proc.wake:
		}
		if l.closing.Load() {
			return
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
		proc.last, proc.retried = time.Now(), false
		proc.mu.Unlock()
		l.begin(answer, proc)
		line, _ := json.Marshal(liveInput{Type: "user", Message: liveMessage{Role: "user", Content: l.prompt(question)}, UUID: claudesession.UUID(turn.ID)})
		if _, err := proc.stdin.Write(append(line, '\n')); err != nil {
			proc.mu.Lock()
			reason := proc.endReason
			proc.mu.Unlock()
			if reason == "" {
				reason = "The live session could not take the turn: " + err.Error()
			}
			l.endTurn(proc, turn, reason, true)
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
		if body, state, tool := liveStatus(event); state != "" {
			proc.seq++
			l.keepStatus(proc, body, state, tool, proc.seq)
		}
		for _, record := range liveRecords(event) {
			proc.seq++
			l.keep(proc, record, proc.seq)
		}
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

// liveRecordRow is one transcript record read from a Claude event.
type liveRecordRow struct {
	kind, body, toolID, data string
}

// keep records one event of a turn for the thread pane.
func (l *LiveSessions) keep(proc *liveProcess, record liveRecordRow, seq int64) {
	turn := proc.current
	if turn == nil || l.board.NoteEvents == nil || record.kind == "" {
		return
	}
	e := &model.NoteEvent{
		NoteID: proc.threadID, RunID: proc.runID, QuestionID: turn.QuestionID,
		Seq: seq, Kind: record.kind, Body: record.body, ToolID: record.toolID, Data: record.data,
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
				body, state, tool = "Writing", "writing", ""
			case "thinking":
				body, state, tool = "Thinking", "thinking", ""
			case "tool_use":
				body, state, tool = "Running "+content.Name, "tool", content.Name
			}
		}
	case "result":
		return "Finished", "done", ""
	}
	return body, state, tool
}

// liveRecords returns the transcript records of every content block in a Claude event.
func liveRecords(event liveEvent) []liveRecordRow {
	out := []liveRecordRow{}
	switch event.Type {
	case "system":
		if event.Subtype != "init" {
			return out
		}
		d, _ := json.Marshal(map[string]any{"subtype": event.Subtype, "model": event.Model, "session": event.SessionID})
		return append(out, liveRecordRow{kind: "system", data: string(d)})
	case "assistant":
		for _, content := range event.Message.Content {
			switch content.Type {
			case "text":
				if strings.TrimSpace(content.Text) == "" {
					continue
				}
				d, _ := json.Marshal(map[string]any{"message_id": event.Message.ID})
				out = append(out, liveRecordRow{kind: "text", body: strings.TrimSpace(content.Text), data: string(d)})
			case "tool_use":
				d, _ := json.Marshal(map[string]any{"name": content.Name, "input": content.Input})
				out = append(out, liveRecordRow{kind: "tool_use", toolID: content.ID, data: string(d)})
			case "thinking":
				if strings.TrimSpace(content.Thinking) == "" {
					continue
				}
				out = append(out, liveRecordRow{kind: "thinking", body: content.Thinking, data: "{}"})
			}
		}
		return out
	case "user":
		for _, content := range event.Message.Content {
			if content.Type == "tool_result" {
				d, _ := json.Marshal(map[string]any{"is_error": content.IsError})
				out = append(out, liveRecordRow{kind: "tool_result", body: string(content.Content), toolID: content.ToolUseID, data: string(d)})
			}
		}
		return out
	case "result":
		input, output, cached, created, cost := liveUsageOf(event)
		d, _ := json.Marshal(map[string]any{
			"subtype": event.Subtype, "is_error": event.IsError,
			"duration_ms": event.DurationMS, "num_turns": event.NumTurns,
			"input_tokens": input, "output_tokens": output,
			"cache_read_input_tokens": cached, "cache_creation_input_tokens": created,
			"cost_usd": cost,
		})
		return append(out, liveRecordRow{kind: "result", body: event.Result, data: string(d)})
	}
	return out
}

// liveRecord returns the first transcript record of Claude event, empty when the event is ignored.
func liveRecord(event liveEvent) (kind, body, toolID, data string) {
	rows := liveRecords(event)
	if len(rows) == 0 {
		return "", "", "", ""
	}
	row := rows[0]
	return row.kind, row.body, row.toolID, row.data
}

// endTurn answers a turn, finishes its run and settles the thread.
func (l *LiveSessions) endTurn(proc *liveProcess, turn *model.LiveTurn, body string, failed bool) {
	ctx := context.Background()
	proc.mu.Lock()
	if proc.current != turn {
		proc.mu.Unlock()
		return
	}
	if err := replyFormError(body); err != nil && !failed {
		if !proc.retried {
			proc.retried = true
			proc.last = time.Now()
			proc.mu.Unlock()
			l.retryAnswer(proc, turn, err)
			return
		}
		body = "The reply's ask form was refused: " + err.Error() + " Continue the turn to ask the answer again."
		failed = true
	}
	proc.retried = false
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
	if p.harness {
		p.closeHarness()
		return
	}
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
	if p.harness {
		p.closeHarness()
		select {
		case <-p.done:
		case <-time.After(p.grace):
		}
		return
	}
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
