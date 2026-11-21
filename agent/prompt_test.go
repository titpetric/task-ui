package agent

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A resumed prompt names the page its answer lands on, from the file its run came with.
func TestPromptPage(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "the page", promptPage(&Agent{}))
	assert.Equal(t, "the run's page", promptPage(&Agent{Env: []string{"TASK_UI_PROMPT_RUN=/tmp/run"}}))
	assert.Equal(t, "the workflow run's page", promptPage(&Agent{Env: []string{"TASK_UI_PROMPT_RUN=/tmp/run", "TASK_UI_PROMPT_WORKFLOW=/tmp/flow"}}))
}

// A thread the run may read is named, never printed; without the tools the text is the thread.
func TestThreadIntro(t *testing.T) {
	t.Parallel()
	last := "the last message is the question"
	assert.Equal(t, "The thread, oldest first; with several messages each is under its author, your earlier answers among them, and "+last+":", threadIntro(&Agent{}, last))

	threaded := &Agent{Env: []string{"TASK_UI_PROMPT_THREAD=th1"}}
	assert.Contains(t, threadIntro(threaded, last), "The thread is th1")
	assert.Contains(t, threadIntro(threaded, last), "read_thread")
	assert.Contains(t, threadIntro(threaded, last), "read_message")
	assert.Contains(t, threadIntro(threaded, last), "The question:")

	forked := &Agent{Env: []string{"TASK_UI_PROMPT_THREAD=th1", "TASK_UI_PROMPT_FORK=th0"}}
	assert.Contains(t, threadIntro(forked, last), "branched from th0")
}

// Every closing line asks for a decision as a form, never as a question in prose.
func TestAnswerLineAsks(t *testing.T) {
	t.Parallel()
	line := answerLine("the page")
	assert.Contains(t, line, "in markdown")
	assert.Contains(t, line, "one ```ask fenced block")
	assert.Contains(t, line, "resumes you with the answers")
}

// The tooling of TASK_UI_TOOLING reads as the tools the run has and
// where to ask one for its usage; nothing without tools.
func TestToolset(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "", toolset(""))
	tools := toolset("git: version control\ngo: Go toolchain")
	assert.Contains(t, tools, "available to you here")
	assert.Contains(t, tools, "git: version control")
	assert.Contains(t, tools, "go: Go toolchain")
	assert.Contains(t, tools, "`<tool> --help`")
}

// A run's context lists the tooling of TASK_UI_TOOLING with the `<tool> --help` hint, and neither without it.
func TestAgent_ContextTooling(t *testing.T) {
	t.Parallel()
	a := &Agent{Env: []string{"TASK_UI_TOOLING=git: version control"}}
	context := a.context()
	assert.Contains(t, context, "git: version control")
	assert.Contains(t, context, "`<tool> --help`")

	empty := (&Agent{}).context()
	assert.NotContains(t, empty, "available to you here")
}
