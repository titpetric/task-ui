package note

import (
	"context"
	"syscall"
	"time"
)

// liveDrain is how often a shutdown reads if a turn is still going.
const liveDrain = 250 * time.Millisecond

// drain waits for the turn in flight to answer, or the context to end.
func (p *liveProcess) drain(ctx context.Context) {
	ticker := time.NewTicker(liveDrain)
	defer ticker.Stop()
	for {
		p.mu.Lock()
		busy := p.current != nil
		p.mu.Unlock()
		if !busy {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-p.done:
			return
		case <-ticker.C:
		}
	}
}

// closeHarness stops a harness turn worker.
func (p *liveProcess) closeHarness() {
	p.stopOnce.Do(func() {
		close(p.stopCh)
		if p.cancel != nil {
			p.cancel()
		}
	})
}

// finish closes stdin and lets the process exit before it is signalled.
func (p *liveProcess) finish() {
	if p.harness {
		p.closeHarness()
		select {
		case <-p.done:
		case <-time.After(p.grace):
		}
		return
	}
	p.stopWatch()
	_ = p.stdin.Close()
	select {
	case <-p.done:
		return
	case <-time.After(p.grace):
	}
	p.signalGroup(syscall.SIGTERM)
	select {
	case <-p.done:
	case <-time.After(time.Second):
		p.signalGroup(syscall.SIGKILL)
	}
}
