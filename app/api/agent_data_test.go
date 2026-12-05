package api

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/task-ui/internal/agentdata"
	"github.com/titpetric/task-ui/internal/assert"
)

// A seed writes the templates, commits them and makes the bare repository; without a
// data directory in the options it writes nothing.
func TestSeedContext(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	silentDir := filepath.Join(t.TempDir(), "agent-data")
	silent := &Handlers{opts: Options{}}
	silent.seedContext(ctx, agentdata.Workspace, "w1", silentDir, "start")
	_, err := os.Stat(silentDir)
	assert.True(t, os.IsNotExist(err))

	data, dir := t.TempDir(), filepath.Join(t.TempDir(), "agent-data")
	h := &Handlers{opts: Options{Data: data}}
	h.seedContext(ctx, agentdata.Workspace, "w1", dir, "start")
	body, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	assert.NoError(t, err)
	assert.Contains(t, string(body), "Managed by task-ui")
	_, err = os.Stat(filepath.Join(data, "internal", "git", "ww1.git"))
	assert.NoError(t, err)

	h.seedContext(ctx, agentdata.Workspace, "w1", dir, "again")
}
