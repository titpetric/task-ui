package note

import (
	"context"
	"fmt"

	"github.com/titpetric/task-ui/app/model"
)

// RetryNote starts the Notes agent that answered a note's thread again, and answers the reply that will hold it.
func (b *Board) RetryNote(ctx context.Context, user *model.User, thread *model.Note, agent string) (*model.Note, error) {
	if user == nil || thread == nil {
		return nil, fmt.Errorf("%w: a retry needs a thread", ErrInvalid)
	}
	answer := user
	if b.Users != nil {
		if agent == "" {
			agent = b.AnswererOf(ctx, thread)
		}
		if agent == "" {
			agent = answerer
		}
		found, err := b.Users.GetByName(ctx, agent)
		if err != nil {
			return nil, fmt.Errorf("%w: no agent %q", ErrInvalid, agent)
		}
		answer = found
	}
	again := b.answerPlaceholder(ctx, thread)
	if again == nil {
		return nil, fmt.Errorf("%w: the reply was not made", ErrInvalid)
	}
	b.dispatchFor(thread, []*model.User{answer}, func(*model.User) *model.Note { return again })
	return again, nil
}
