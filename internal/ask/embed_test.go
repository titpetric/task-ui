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
