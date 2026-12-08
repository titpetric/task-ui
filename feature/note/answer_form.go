package note

import (
	"github.com/titpetric/task-ui/feature/askhuman"
)

// replyFormError returns the first ask form in a reply that the dialect refuses.
func replyFormError(body string) error {
	for _, block := range askhuman.Blocks(body) {
		if block.Err != nil {
			return block.Err
		}
	}
	return nil
}
