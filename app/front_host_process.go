package app

import (
	"context"
	"time"

	"github.com/titpetric/task-ui/phpfront"
)

// Processes returns the live Claude sessions, each with the memory its group holds.
func (h *FrontHost) Processes(context.Context) []phpfront.Process {
	if h == nil || h.Board == nil || h.Board.Live == nil {
		return nil
	}
	var out []phpfront.Process
	for _, proc := range h.Board.Live.Processes() {
		idle := ""
		if !proc.Idle.IsZero() {
			idle = proc.Idle.UTC().Format(time.RFC3339)
		}
		out = append(out, phpfront.Process{
			ThreadID: proc.ThreadID, Question: proc.Question, PID: proc.PID, RSS: proc.RSS, Active: proc.Active,
			UserID: proc.UserID, UserName: proc.UserName, Folder: proc.Folder, Dir: proc.Dir, Session: proc.Session, Idle: idle,
		})
	}
	return out
}
