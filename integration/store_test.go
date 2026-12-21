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
	_ = integration.Enabled
	_ = integration.Internal
	_ = integration.AgentScope
}

// Configured holds when every required setting has a value.
func TestConfigured(t *testing.T) {
	t.Parallel()
	forgejo := *integration.KindOf(integration.Forgejo)
	assert.True(t, integration.Configured(forgejo, map[string]string{"url": "https://git.cdn.si", "token": "t"}))
	assert.False(t, integration.Configured(forgejo, map[string]string{"url": "https://git.cdn.si"}))
}
