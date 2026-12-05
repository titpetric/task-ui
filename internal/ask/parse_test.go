package ask

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A markdown document is cut at its headings, each chunk starting at the heading's line.
func TestMarkdownChunks(t *testing.T) {
	t.Parallel()
	chunks := markdownChunks("# Deploy\nrun it\n\n## Roll back\nundo it\n")
	assert.Len(t, chunks, 2)
	assert.Contains(t, chunks[0].Text, "# Deploy")
	assert.Equal(t, 1, chunks[0].Start)
	assert.Contains(t, chunks[1].Text, "## Roll back")
	assert.Equal(t, 4, chunks[1].Start)
}

// A Go file's declarations are chunks and symbols, and a call in a body is a ref to the declared name.
func TestGoParse(t *testing.T) {
	t.Parallel()
	src := []byte(`package x

// Deploy runs the deployment.
func Deploy() { Helper() }

// Helper helps.
func Helper() {}
`)
	chunks, symbols := goParse("deploy.go", src, map[string]bool{"Deploy": true, "Helper": true})
	assert.Len(t, chunks, 2)
	assert.Contains(t, chunks[0].Text, "Deploy runs the deployment.")
	assert.Contains(t, chunks[0].Text, "func Deploy()")
	assert.Len(t, symbols, 2)
	assert.Equal(t, "Deploy", symbols[0].Name)
	assert.Equal(t, "func", symbols[0].Kind)
	assert.Equal(t, []string{"Helper"}, symbols[0].Refs)
}

// A PHP file's documented class and method are symbols, and the method carries its class.
func TestPHPParse(t *testing.T) {
	t.Parallel()
	src := []byte(`<?php
/**
 * Deploys the site.
 */
class Deploy {
	/** Runs it. */
	public function run() {}
}
`)
	chunks, symbols := phpParse("deploy.php", src)
	assert.Len(t, chunks, 2)
	assert.Len(t, symbols, 2)
	assert.Equal(t, "Deploy", symbols[0].Name)
	assert.Equal(t, "type", symbols[0].Kind)
	assert.Equal(t, "run", symbols[1].Name)
	assert.Equal(t, "func", symbols[1].Kind)
	assert.Equal(t, "Deploy", symbols[1].Parent)
}
