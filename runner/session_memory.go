package runner

import (
	"fmt"
	"time"
)

// KillForMemory ends a run whose group went over its memory limit.
func (s *Session) KillForMemory(message string, grace time.Duration) {
	s.mu.Lock()
	if s.killed || s.stopped {
		s.mu.Unlock()
		return
	}
	s.killed, s.killMessage = true, message
	s.Run.Message = message
	proc := s.proc
	s.mu.Unlock()
	fmt.Fprintf(s, "\r\n\x1b[31m%s\x1b[0m\r\n", message)
	if proc != nil {
		proc.Stop(grace)
	}
}
