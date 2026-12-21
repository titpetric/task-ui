package api

import (
	"github.com/titpetric/task-ui/app/model"
)

// ThreadView is a thread with its replies, oldest first.
type ThreadView struct {
	model.Note
	Replies []model.Note `json:"replies"`
}
