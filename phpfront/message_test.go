package phpfront

import (
	"testing"

	"github.com/titpetric/phpscript/model"

	"github.com/titpetric/task-ui/internal/assert"
)

// A note's text reaches a script through the same renderer a page uses, which
// internal/markdown covers in full.
func TestMessage(t *testing.T) {
	t.Parallel()

	out := Message("see **this** and <script>alert(1)</script>", "/users/", nil)
	assert.Contains(t, out, "<strong>this</strong>")
	assert.NotContains(t, out, "<script>", "the renderer escapes what the author wrote")
	assert.Contains(t, out, "&lt;script&gt;")
}

// names reads whatever spelling of a list the runtime hands over, because a
// page asks about many rows at once with array_keys and that answers a Go
// slice rather than an array.
func TestNames(t *testing.T) {
	t.Parallel()

	array := model.NewArraySize(2)
	array.Append("infra")
	array.Append("malta/deploy")
	assert.Equal(t, []string{"infra", "malta/deploy"}, names(array), "an array a script wrote")

	assert.Equal(t, []string{"infra"}, names([]any{"infra"}), "what array_keys answers")
	assert.Equal(t, []string{"infra"}, names([]string{"infra"}))

	// A blank entry is no name, so a list with a hole in it asks about the
	// rows that are there.
	holed := model.NewArraySize(3)
	holed.Append("infra")
	holed.Append("  ")
	holed.Append(nil)
	assert.Equal(t, []string{"infra"}, names(holed))

	// A value that is no list reads as no names, rather than panicking in a
	// binding a template called.
	assert.Equal(t, []string{}, names(nil))
	assert.Equal(t, []string{}, names("infra"))
	assert.Equal(t, []string{}, names(42))
}

// fields keys the way PHP keys: a string key as itself, and a list index as
// its decimal, so a form posted as a list and one posted as a map both reach
// the Go caller as a map.
func TestFields(t *testing.T) {
	t.Parallel()

	array := model.NewArraySize(2)
	array.Set("token", "t")
	array.Set("who", "ops")
	assert.Equal(t, map[string]any{"token": "t", "who": "ops"}, fields(array))

	list := model.NewArraySize(2)
	list.Append("first")
	list.Append("second")
	assert.Equal(t, map[string]any{"0": "first", "1": "second"}, fields(list))

	assert.Equal(t, map[string]any{}, fields(nil))
}
