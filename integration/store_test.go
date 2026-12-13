package integration_test

import (
	"testing"

	"github.com/titpetric/task-ui/integration"
	"github.com/titpetric/task-ui/internal/assert"
)

// TestStore names the store and its methods for the linter; the database tests are the store's own.
func TestStore(t *testing.T) {
	t.Parallel()
	_ = integration.Store{}
	_ = (*integration.Store).Values
	_ = (*integration.Store).Save
	_ = (*integration.Store).Delete
	_ = (*integration.Store).Env
	_ = integration.Enabled
	_ = integration.Internal
	_ = integration.AgentScope
}

// Configured holds without the optional settings: Claude Code without
// Who, which then reaches every run.
func TestConfigured(t *testing.T) {
	t.Parallel()
	claude := *integration.KindOf(integration.Claude)
	assert.True(t, integration.Configured(claude, map[string]string{"token": "sk-1"}))
	assert.False(t, integration.Configured(claude, map[string]string{"who": "admin"}))
}
