package detector

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// invokeNames reads a task or atkins call from a step's command.
func TestInvokeNames(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		command string
		want    []string
	}{
		{"task: schema", []string{"schema"}},
		{"task test", []string{"test"}},
		{"task -t other.yml build", nil},
		{"task -l", nil},
		{"atkins build", []string{"build"}},
		{"atkins", []string{"default"}},
		{"atkins -l", nil},
		{"atkins -f other.yml build", nil},
		{"run: atkins deps", []string{"deps"}},
		{"go test ./...", nil},
		{"atkins ${{ job }}", nil},
	} {
		assert.EqualValues(t, tc.want, invokeNames(tc.command), tc.command)
	}
}

// invocations skips a job that runs in another directory and reads task steps.
func TestInvocations(t *testing.T) {
	t.Parallel()
	spec := &fileSpec{Jobs: map[string]jobSpec{
		"default": {Cmds: []stepSpec{{Task: "schema"}, {Run: "atkins build"}}},
		"front":   {Dir: "phpfront/app", Cmds: []stepSpec{{Run: "atkins"}}},
		"build":   {},
	}}
	got := invocations(spec)
	assert.EqualValues(t, []string{"schema", "build"}, got["default"])
	_, ok := got["front"]
	assert.False(t, ok, "a job in another directory calls nothing here")
}
