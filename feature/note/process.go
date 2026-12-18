package note

import (
	"sort"
	"time"

	"github.com/titpetric/task-ui/internal/memwatch"
)

// Process reports a live Claude session and what its process group holds on the machine.
type Process struct {
	ThreadID string
	Question string
	PID      int
	RSS      uint64
	Active   bool
	UserID   string
	UserName string
	Folder   string
	Dir      string
	Session  string
	Idle     time.Time
}

// Processes returns the live sessions held now, longest idle first.
func (l *LiveSessions) Processes() []Process {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	held := make([]*liveProcess, 0, len(l.procs))
	for _, proc := range l.procs {
		held = append(held, proc)
	}
	l.mu.Unlock()
	out := make([]Process, 0, len(held))
	for _, proc := range held {
		proc.mu.Lock()
		active, last := proc.current != nil, proc.last
		proc.mu.Unlock()
		rss := uint64(0)
		if !proc.harness {
			rss = memwatch.ProcessRSS(proc.pgid)
			if proc.ownGroup {
				if group, err := memwatch.GroupRSS(proc.pgid); err == nil {
					rss = group
				}
			}
		}
		out = append(out, Process{
			ThreadID: proc.threadID, Question: proc.root.Body, PID: proc.pgid, RSS: rss, Active: active,
			UserID: proc.userID, UserName: proc.userName, Folder: proc.folder, Dir: proc.dir, Session: proc.session, Idle: last,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Idle.Before(out[j].Idle) })
	return out
}
