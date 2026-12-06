package model_test

import (
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// SidebarDefaults lists the pages of one instance in the order they open, and Ask is the workspace's.
func TestSidebarDefaults(t *testing.T) {
	t.Parallel()
	rows := model.SidebarDefaults()
	assert.Equal(t, 8, len(rows))
	assert.Equal(t, "/", rows[0].Href)
	assert.Equal(t, "/ask", rows[6].Href)
	assert.Equal(t, "workspace/view", rows[6].Rule)
	assert.Equal(t, model.RuleSettings, rows[7].Rule)
}

// IsModule separates a module's row from a view of the front end's own.
func TestSidebar_IsModule(t *testing.T) {
	t.Parallel()
	assert.True(t, (&model.Sidebar{Kind: model.SidebarModule}).IsModule())
	assert.False(t, (&model.Sidebar{Kind: model.SidebarView}).IsModule())
}
