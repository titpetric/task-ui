package api

import (
	"context"

	"github.com/titpetric/task-ui/internal/agentcfg"
	"github.com/titpetric/task-ui/internal/folder"
)

// agentJobProblem reports why a built-in agent terminal cannot start, "" when it can.
func (h *Handlers) agentJobProblem(ctx context.Context, job *folder.Job) string {
	if !job.IsAgent() {
		return ""
	}
	if h.opts.Agents == nil || h.opts.Agents.Harnesses == nil || h.opts.Agents.Models == nil {
		return "agent harnesses aren't available on this instance"
	}
	def, err := h.opts.Agents.Harnesses.Get(ctx, job.AgentHarness)
	if err != nil {
		return "no harness " + job.AgentHarness
	}
	if def.Enabled == 0 {
		return "harness " + job.AgentHarness + " is disabled"
	}
	if _, err := h.opts.Agents.Models.Get(ctx, job.AgentModelID); err != nil {
		return "no model resource " + job.AgentModelID
	}
	return ""
}

// agentJobEnv pins a built-in agent terminal to its harness and model resource.
func agentJobEnv(job *folder.Job) []string {
	if !job.IsAgent() {
		return nil
	}
	return []string{
		agentcfg.EnvHarnessPin + "=" + job.AgentHarness,
		agentcfg.EnvModelID + "=" + job.AgentModelID,
	}
}
