package storage

import (
	"testing"
)

// TestAgentModelStorage names the model resource and combo stores and their methods for the linter; the database tests are the integration file.
func TestAgentModelStorage(t *testing.T) {
	t.Parallel()
	_ = NewModelResourceStorage
	_ = (*ModelResourceStorage).Get
	_ = (*ModelResourceStorage).List
	_ = (*ModelResourceStorage).Default
	_ = (*ModelResourceStorage).Create
	_ = (*ModelResourceStorage).Update
	_ = (*ModelResourceStorage).Delete
	_ = NewHarnessModelStorage
	_ = (*HarnessModelStorage).Get
	_ = (*HarnessModelStorage).List
	_ = (*HarnessModelStorage).Default
	_ = (*HarnessModelStorage).Create
	_ = (*HarnessModelStorage).Update
	_ = (*HarnessModelStorage).Delete
	_ = (*AgentStorage).Effective
}
