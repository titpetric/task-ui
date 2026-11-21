package note

import (
	"testing"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/assert"
)

// A branch opens with the last reply quoted, under the name that said it.
func TestBranchBody(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "what now", branchBody(nil, "  what now\n"))
	said := &model.Note{UserName: "claude", Body: "the build failed\non main"}
	assert.Equal(t, "> claude wrote:\n> the build failed\n> on main\n\n@consuela look", branchBody(said, "@consuela look"))
}

// A plan asks for a run when the thread's agent answers or an agent branches.
func TestAskPlan_Asks(t *testing.T) {
	t.Parallel()
	assert.False(t, askPlan{}.asks())
	assert.True(t, askPlan{answer: true}.asks())
	assert.True(t, askPlan{forks: []string{"consuela"}}.asks())
}
