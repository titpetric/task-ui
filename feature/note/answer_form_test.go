package note

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A reply without an ask fence is posted whole.
func TestReplyFormError_Plain(t *testing.T) {
	t.Parallel()
	assert.NoError(t, replyFormError("the deploy failed on the pull"))
}

// A reply whose ask form the dialect reads is posted whole.
func TestReplyFormError_Valid(t *testing.T) {
	t.Parallel()
	body := "Pick one.\n\n```ask\nfields:\n  - {key: a, component: text}\n```\n"
	assert.NoError(t, replyFormError(body))
}

// A reply whose ask form the dialect refuses names the field it refused.
func TestReplyFormError_Invalid(t *testing.T) {
	t.Parallel()
	body := "Pick one.\n\n```ask\nfields:\n  - {component: text}\n```\n"
	err := replyFormError(body)
	assert.ErrorContains(t, err, "ask:")
	assert.ErrorContains(t, err, "no key")
}
