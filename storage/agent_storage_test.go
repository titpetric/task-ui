package storage

import (
	"testing"
)

// TestAgentStorage names the agent profile store and its methods for the linter; the database tests are the integration file.
func TestAgentStorage(t *testing.T) {
	t.Parallel()
	_ = NewAgentStorage
	_ = (*AgentStorage).Get
	_ = (*AgentStorage).List
	_ = (*AgentStorage).Default
	_ = (*AgentStorage).Set
	_ = (*AgentStorage).Delete
}
