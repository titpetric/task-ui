package api

import (
	"context"
	"log/slog"

	"github.com/titpetric/task-ui/internal/agentdata"
)

// seedContext renders, commits and pushes a workspace's or project's context; a failure is logged, not fatal.
func (h *Handlers) seedContext(ctx context.Context, kind agentdata.Kind, id, dir, message string) {
	if h.opts.Data == "" || id == "" || dir == "" {
		return
	}
	if err := agentdata.Ensure(ctx, h.opts.Data, kind, id, dir, message); err != nil {
		slog.Warn("the context did not seed", "kind", kind, "dir", dir, "err", err)
	}
}
