package ask_test

import (
	"testing"

	"github.com/titpetric/task-ui/internal/ask"
	"github.com/titpetric/task-ui/internal/assert"
)

// Words lowercases and splits on everything that is not a letter or a digit.
func TestWords(t *testing.T) {
	t.Parallel()
	assert.Equal(t, []string{"deploy", "the", "site", "v2"}, ask.Words("Deploy the-site, v2!"))
	assert.Equal(t, []string{}, ask.Words("..."))
}

// Terms folds a word's endings and drops the stop words a question and a document share.
func TestTerms(t *testing.T) {
	t.Parallel()
	assert.Equal(t, []string{"deploy", "workspace", "template"}, ask.Terms("Deploying workspaces to the template"))
	assert.Equal(t, []string{}, ask.Terms("how do I the"))
}

// Stem drops a plural, past and progressive ending, and leaves a short word alone.
func TestStem(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "workspace", ask.Stem("workspaces"))
	assert.Equal(t, "property", ask.Stem("properties"))
	assert.Equal(t, "deploy", ask.Stem("deployed"))
	assert.Equal(t, "deploy", ask.Stem("deploying"))
	assert.Equal(t, "process", ask.Stem("process"))
	assert.Equal(t, "used", ask.Stem("used"))
}

// Embed makes a unit vector, and texts that share words point closer than texts that share none.
func TestEmbed(t *testing.T) {
	t.Parallel()
	deploy := ask.Embed("deploy the site")
	assert.Len(t, deploy, ask.Dims*4)
	assert.Greater(t, ask.Cosine(deploy, deploy), 0.999, "a unit vector against itself")
	elsewhere := ask.Embed("bake the bread")
	assert.Greater(t, ask.Cosine(deploy, ask.Embed("how do I deploy")), ask.Cosine(deploy, elsewhere))
	assert.Equal(t, 0.0, ask.Cosine(deploy, []byte{1, 2, 3}), "a vector of another length")
	assert.Len(t, ask.Embed(""), 0, "no words, no vector")
}
