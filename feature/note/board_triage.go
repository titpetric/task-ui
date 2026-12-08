package note

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/storage"
)

// triageMu opens one triage thread a failed run, whatever event asks.
var triageMu sync.Mutex

// TriageQuestion is the question of the thread a schedule's triage asks
// about its failed run; instructions pairs it with claude.RunTriage.
const TriageQuestion = "Triage this failed run."

// FailureQuestion is the question of the thread a run a user started
// that failed opens; instructions pairs it with claude.RunFailureTriage.
const FailureQuestion = "Why did this run fail?"

// The verdicts of a triage, the Result line Claude's answer ends with.
const (
	TriageResolved   = "resolved"
	TriageUnresolved = "not resolved"
	TriageNoAction   = "no action"
)

// verdictLine is the Result line of a triage's answer, markdown emphasis
// and a closing stop allowed around it.
var verdictLine = regexp.MustCompile(`(?i)^[\s*_\x60]*result:\s*(resolved|not\s+resolved|no\s+action)[\s*_\x60.]*$`)

// Verdict returns the verdict of Claude's last Result line, or TriageUnresolved.
func Verdict(answer string) string {
	lines := strings.Split(answer, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		m := verdictLine.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		return strings.Join(strings.Fields(strings.ToLower(m[1])), " ")
	}
	return TriageUnresolved
}

// TriageNote returns the note a triage leaves on the board: the task, the verdict and the run's link under baseURL, a bare path for an empty baseURL.
func TriageNote(baseURL, folder, job, runID, verdict string) string {
	link := strings.TrimSuffix(baseURL, "/") + "/runs/" + runID
	return fmt.Sprintf("Attempted triage of failing %s/%s task, result: %s. Info: [%s](%s)", folder, job, verdict, link, link)
}

// TriageRun asks Claude to triage a failed scheduled run and returns its verdict.
func (b *Board) TriageRun(stop context.Context, user *model.User, runID string) (*model.Note, string, error) {
	ctx := context.Background()
	if b.Runs == nil {
		return nil, "", fmt.Errorf("%w: prompts about runs aren't available on this instance", ErrNoPrompt)
	}
	if user == nil {
		return nil, "", fmt.Errorf("%w: a prompt needs an author", ErrInvalid)
	}
	run, err := b.Runs.Get(ctx, runID)
	if err != nil {
		return nil, "", err
	}
	if !user.CanSee(run.Folder) || run.IsClaude() {
		return nil, "", fmt.Errorf("%w: no such run", ErrNoPrompt)
	}
	if !b.permissions(ctx, user).Allowed("prompt/edit") {
		return nil, "", ErrForbidden
	}
	req, err := b.promptRequest(ctx, user, run.Where())
	if err != nil {
		return nil, "", err
	}
	thread := &model.Note{
		Channel: model.ChannelNotes, UserID: user.ID, UserName: user.Name, Body: TriageQuestion,
		Dir: run.Where(), AboutRunID: run.ID, State: model.NoteOpen,
	}
	if thread.WorkspaceID = b.Runner.WorkspaceID(ctx, req); thread.WorkspaceID == "" {
		thread.WorkspaceID = b.defaultWorkspaceID(ctx)
	}
	if err := b.Notes.Create(ctx, thread); err != nil {
		return nil, "", err
	}
	b.publish(thread)
	req, answer, cleanup, ok := b.promptEnv(thread, thread, req, nil)
	if !ok {
		return nil, "", ErrPromptFailed
	}
	defer cleanup()
	req.Env = append(req.Env, b.hosts(ctx)...)
	answered := b.run(stop, thread, thread, req, answer, "The triage", nil)
	if stop.Err() != nil {
		return nil, "", stop.Err()
	}
	verdict := TriageUnresolved
	if answered && thread.State == model.NoteDone {
		verdict = Verdict(b.lastReply(ctx, thread))
	}
	note, err := b.Post(ctx, user, "", TriageNote(b.BaseURL, run.Folder, run.Job, run.ID, verdict))
	return note, verdict, err
}

// TriageFailure opens the triage thread of a failed run a user started, or the one it has.
func (b *Board) TriageFailure(ctx context.Context, user *model.User, runID string) (*model.Note, error) {
	if b.Runs == nil || b.Notes == nil {
		return nil, fmt.Errorf("%w: prompts about runs aren't available on this instance", ErrNoPrompt)
	}
	if user == nil {
		return nil, fmt.Errorf("%w: a prompt needs an author", ErrInvalid)
	}
	run, err := b.Runs.Get(ctx, runID)
	if err != nil {
		return nil, err
	}
	if run.State != string(model.StateFailed) || run.ExitCode == 0 || run.Scheduled != 0 || run.ParentID != "" ||
		!user.CanSee(run.Folder) || run.IsClaude() || run.IsHost() {
		return nil, fmt.Errorf("%w: no such failed run", ErrNoPrompt)
	}
	if !b.permissions(ctx, user).Allowed("prompt/edit") {
		return nil, ErrForbidden
	}

	triageMu.Lock()
	defer triageMu.Unlock()

	threads, err := b.Notes.List(ctx, storage.NoteFilter{Prompts: true, AboutRunID: run.ID})
	if err != nil {
		return nil, err
	}
	for i := range threads {
		if threads[i].Body == FailureQuestion {
			thread := threads[i]
			return &thread, nil
		}
	}

	return b.ask(ctx, user, "", run.Where(), run.ID, "", FailureQuestion, Spoken{}, "", "failure")
}
