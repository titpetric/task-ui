package main

import (
	"bytes"
	"context"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A step's home is the flag, else $TASK_UI_HOME, else $HOME.
func TestStepHome(t *testing.T) {
	t.Setenv("TASK_UI_HOME", "/ctx")
	t.Setenv("HOME", "/home/agent")
	assert.Equal(t, "/named", stepHome("/named"))
	assert.Equal(t, "/ctx", stepHome(""))
	t.Setenv("TASK_UI_HOME", "")
	assert.Equal(t, "/home/agent", stepHome(""))
}

// A step without a command says how it is called.
func TestStepCommandUsage(t *testing.T) {
	t.Parallel()
	var stdout bytes.Buffer
	err := stepCommand(context.Background(), nil, &stdout)
	assert.Equal(t, stepUsage, err.Error())
	assert.Equal(t, "", stdout.String())
}
