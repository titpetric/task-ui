package note

import (
	"context"
	"log/slog"
	"strings"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/runner"
)

// askPlan is the work a message asks for: the thread's agent, and the agents that get a thread of their own.
type askPlan struct {
	answer bool
	forks  []string
}

// planned returns the work a message asks for; fresh marks the message that opens a thread.
func (b *Board) planned(ctx context.Context, user *model.User, thread *model.Note, body string, fresh bool) askPlan {
	names := b.named(ctx, user.Name, body)
	current := b.AnswererOf(ctx, thread)
	plan := askPlan{answer: fresh || len(names) == 0 && !user.AgentReply}
	for _, agent := range b.agents(ctx, names) {
		if agent.Name == current {
			plan.answer = true
			continue
		}
		plan.forks = append(plan.forks, agent.Name)
	}
	return plan
}

// asks reports whether the plan starts a run.
func (p askPlan) asks() bool {
	return p.answer || len(p.forks) > 0
}

// runPlan starts the runs a plan asks for: the thread's agent in the thread, and a thread of its own for each agent it branches to.
func (b *Board) runPlan(ctx context.Context, user *model.User, thread, question *model.Note, req runner.Request, plan askPlan) {
	if plan.answer {
		b.dispatchPrompt(thread, question, req, nil)
	}
	for _, agent := range plan.forks {
		b.branch(ctx, user, thread, question, req, agent)
	}
}

// replyPrompt writes a reply in a prompt's thread and starts the work it asks for, as an agent's report does.
func (b *Board) replyPrompt(ctx context.Context, user *model.User, parent *model.Note, body string) (*model.Note, error) {
	note := &model.Note{Channel: model.ChannelNotes, ParentID: parent.ID, UserID: user.ID, UserName: user.Name, Body: body}
	note.WorkspaceID, note.Dir, note.AboutRunID, note.AboutWorkflowRunID, note.Area = parent.WorkspaceID, parent.Dir, parent.AboutRunID, parent.AboutWorkflowRunID, parent.Area
	plan := b.planned(ctx, user, parent, body, false)
	if err := b.Notes.Create(ctx, note); err != nil {
		return nil, err
	}
	b.publish(note)
	if !plan.asks() {
		return note, nil
	}
	req, err := b.promptRequest(ctx, user, parent.Dir, parent.AboutWorkflowRunID != "")
	if err != nil {
		slog.Warn("a report's branch did not start", "note", note.ID, "err", err)
		return note, nil
	}
	if plan.answer {
		if err := b.Notes.SetState(ctx, parent.ID, model.NoteOpen, ""); err != nil {
			return nil, err
		}
		parent.State = model.NoteOpen
		b.publish(parent)
	}
	b.runPlan(ctx, user, parent, note, req, plan)
	return note, nil
}

// branch starts the thread an agent a message names answers in, with fork_of back to this one.
func (b *Board) branch(ctx context.Context, user *model.User, thread, question *model.Note, req runner.Request, agent string) *model.Note {
	note := &model.Note{
		Channel: thread.Channel, UserID: user.ID, UserName: user.Name, Body: branchBody(b.lastSaid(ctx, thread, question), question.Body),
		ForkOf: thread.ID, WorkspaceID: thread.WorkspaceID, Dir: thread.Dir, AboutRunID: thread.AboutRunID,
		AboutWorkflowRunID: thread.AboutWorkflowRunID, Area: thread.Area, Agent: agent, State: model.NoteOpen, Origin: thread.Origin,
	}
	if err := b.Notes.Create(ctx, note); err != nil {
		slog.Warn("thread not branched", "thread", thread.ID, "agent", agent, "err", err)
		return nil
	}
	b.publish(note)
	b.dispatchPrompt(note, note, req, nil)
	return note
}

// lastSaid is the last reply with words before the message, or nil.
func (b *Board) lastSaid(ctx context.Context, thread, before *model.Note) *model.Note {
	replies, err := b.Notes.Replies(ctx, []string{thread.ID})
	if err != nil {
		return nil
	}
	var last *model.Note
	for i := range replies[thread.ID] {
		reply := &replies[thread.ID][i]
		if before != nil && reply.ID == before.ID {
			break
		}
		if strings.TrimSpace(reply.Body) != "" {
			last = reply
		}
	}
	return last
}

// branchBody quotes the last reply a branch carries, then the message that opened it.
func branchBody(last *model.Note, body string) string {
	body = strings.TrimSpace(body)
	if last == nil {
		return body
	}
	quoted := strings.ReplaceAll(strings.TrimSpace(last.Body), "\n", "\n> ")
	return "> " + last.UserName + " wrote:\n> " + quoted + "\n\n" + body
}
