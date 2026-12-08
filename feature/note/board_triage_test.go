package note_test

import (
	"context"
	"testing"

	"github.com/titpetric/task-ui/feature/note"
	"github.com/titpetric/task-ui/internal/assert"
)

// A triage on an instance with no runs refuses before it reads anything.
func TestBoard_TriageRun(t *testing.T) {
	t.Parallel()
	_, _, err := (&note.Board{}).TriageRun(context.Background(), nil, "r1")
	assert.ErrorIs(t, err, note.ErrNoPrompt)
}

// A failed run's triage refuses the same way without run storage.
func TestBoard_TriageFailure(t *testing.T) {
	t.Parallel()
	_, err := (&note.Board{}).TriageFailure(context.Background(), nil, "r1")
	assert.ErrorIs(t, err, note.ErrNoPrompt)
}

// The verdict is the last Result line, in any case, spacing or
// emphasis; an answer missing that line is not resolved.
func TestVerdict(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, answer, verdict string
	}{
		{"resolved", "The script read a file that was not there.\n\nResult: resolved\nAdded config.yml and committed it.", note.TriageResolved},
		{"not resolved", "Result: not resolved\nThe registry is down.", note.TriageUnresolved},
		{"no action", "Result: no action\nTransient network error.", note.TriageNoAction},
		{"case and spacing", "  result:   NO   ACTION  ", note.TriageNoAction},
		{"bold", "**Result: resolved**", note.TriageResolved},
		{"code and stop", "`Result: not resolved`.", note.TriageUnresolved},
		{"the last line decides", "Result: no action\n\nOn a second look:\nResult: resolved\nFixed the path.", note.TriageResolved},
		{"missing", "I looked at the run and found nothing.", note.TriageUnresolved},
		{"empty", "", note.TriageUnresolved},
		{"in a sentence", "The result: resolved, I think.", note.TriageUnresolved},
		{"another word", "Result: fixed", note.TriageUnresolved},
	}
	for _, c := range cases {
		assert.Equal(t, c.verdict, note.Verdict(c.answer), c.name)
	}
}

// The note names the task, the verdict and the run's link, the link's
// text the link itself, under the base URL or as a bare path for an empty one.
func TestTriageNote(t *testing.T) {
	t.Parallel()
	assert.Equal(t,
		"Attempted triage of failing infra/plan task, result: resolved. Info: [https://task.example/runs/r1](https://task.example/runs/r1)",
		note.TriageNote("https://task.example/", "infra", "plan", "r1", note.TriageResolved))
	assert.Equal(t,
		"Attempted triage of failing acme/api/test task, result: no action. Info: [/runs/r2](/runs/r2)",
		note.TriageNote("", "acme/api", "test", "r2", note.TriageNoAction))
}
