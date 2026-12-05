package main

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A run's memory defaults name the workspace folder and the project folder, not the context directories.
func TestMemoryDefaults(t *testing.T) {
	t.Setenv("TASK_UI_WORKSPACE", "malta")
	for folder, want := range map[string]string{
		"malta":                 "",
		"malta/agent-data":      "",
		"malta/dockerfiles":     "malta/dockerfiles",
		"malta/dockerfiles/sub": "malta/dockerfiles",
		"other/sub":             "",
	} {
		t.Setenv("TASK_UI_FOLDER", folder)
		workspace, project := memoryDefaults()
		assert.Equal(t, "malta", workspace)
		assert.Equal(t, want, project, folder)
	}
	t.Setenv("TASK_UI_WORKSPACE", "")
	t.Setenv("TASK_UI_FOLDER", "malta/dockerfiles")
	workspace, project := memoryDefaults()
	assert.Equal(t, "", workspace)
	assert.Equal(t, "", project, "no workspace, no project")
}

// The memory database is the flag, else memory/memory.db under the run's HOME.
func TestMemoryPath(t *testing.T) {
	assert.Equal(t, "/data/memory.db", memoryPath("/data/memory.db"))
	t.Setenv("TASK_UI_HOME", "/root/work/malta/agent-data")
	assert.Equal(t, "/root/work/malta/agent-data/memory/memory.db", memoryPath(""))
	t.Setenv("TASK_UI_HOME", "")
	t.Setenv("HOME", "/root")
	assert.Equal(t, "/root/memory/memory.db", memoryPath(""))
}

// A point is one of four kinds.
func TestValidMemoryKind(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"faq", "fact", "procedure", "decision"} {
		assert.True(t, validMemoryKind(kind), kind)
	}
	assert.False(t, validMemoryKind(""), "no kind")
	assert.False(t, validMemoryKind("note"), "an unknown kind")
}
