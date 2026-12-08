package note

import (
	"encoding/json"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/claudesession"
)

// retryAnswer asks the agent again for a reply whose ask form the dialect refused.
func (l *LiveSessions) retryAnswer(proc *liveProcess, turn *model.LiveTurn, why error) {
	text := "Your reply was not posted: " + why.Error() + " Send the full answer again with that ask form corrected; nothing else changed."
	line, _ := json.Marshal(liveInput{Type: "user", Message: liveMessage{Role: "user", Content: text}, UUID: claudesession.UUID(turn.ID + "/form")})
	if _, err := proc.stdin.Write(append(line, '\n')); err != nil {
		l.endTurn(proc, turn, "The live session could not take the correction: "+err.Error(), true)
	}
}
