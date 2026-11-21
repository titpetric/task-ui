package markdown_test

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
	"github.com/titpetric/task-ui/internal/markdown"
)

// A note's text is rendered through the renderer that owns the content
// security policy, so raw HTML in it shows as text and never as markup. The
// mentions are marked on the escaped text, after that.
func TestMessage(t *testing.T) {
	t.Parallel()

	out := markdown.Message("see **this** and <script>alert(1)</script>", "/users/", nil)
	assert.Contains(t, out, "<strong>this</strong>")
	assert.NotContains(t, out, "<script>", "the renderer escapes what the author wrote")
	assert.Contains(t, out, "&lt;script&gt;")
}

// A line break is kept as one, because a note is written in a textarea and
// read back as it was typed.
func TestMessage_HardBreaks(t *testing.T) {
	t.Parallel()

	assert.Contains(t, markdown.Message("one\ntwo", "/users/", nil), "<br")
}

// A name the instance knows becomes a link under the prefix, which carries the
// mount path; every other mention is marked and not linked, so a note naming
// somebody who left still reads as naming them.
func TestMessage_Mentions(t *testing.T) {
	t.Parallel()

	out := markdown.Message("@ann and @bob", "/development/users/", []string{"ann"})
	assert.Contains(t, out, `<a class="mention" href="/development/users/ann">@ann</a>`)
	assert.Contains(t, out, `<span class="mention">@bob</span>`)

	// A name needing escaping in a path is escaped in the href and left as
	// written in the text.
	escaped := markdown.Message("@a b", "/users/", []string{"a"})
	assert.Contains(t, escaped, `href="/users/a"`)
}

// A mention is only a mention where a note names a user. A job ID reads as
// @kind:name, and the colon is what tells the two apart: marking one would
// link a terminal to a user page that does not exist.
func TestMessage_JobIsNoMention(t *testing.T) {
	t.Parallel()

	out := markdown.Message("ran @host:dev1 and @shell", "/users/", []string{"host", "shell"})
	assert.Contains(t, out, "@host:dev1")
	assert.NotContains(t, out, `href="/users/host"`)
	assert.Contains(t, out, `<a class="mention" href="/users/shell">@shell</a>`, "no colon is a name")
}

// What leads a mention is kept: a name after an opening bracket or a comma is
// marked, and one inside a longer word is not, which is how an email address
// in a note survives.
func TestMessage_Leads(t *testing.T) {
	t.Parallel()

	out := markdown.Message("(@ann, @bob)", "/users/", []string{"ann", "bob"})
	assert.Contains(t, out, "(<a class=\"mention\"")
	assert.Contains(t, out, ", <a class=\"mention\"")

	assert.NotContains(t, markdown.Message("mail ops@example.com", "/users/", []string{"example"}), "mention")
}
