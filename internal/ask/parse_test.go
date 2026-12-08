package ask

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A markdown document is cut into the sentences of its prose, each sentence
// keeping the line it starts on, and a heading or a list item is one chunk.
func TestMarkdownChunks(t *testing.T) {
	t.Parallel()
	chunks := markdownChunks("# Deploy\n\nRun the build. It deploys\nthe image.\n\n- one item\n- another\n")
	assert.Len(t, chunks, 5)
	assert.Equal(t, "# Deploy", chunks[0].Text)
	assert.Equal(t, 1, chunks[0].Start)
	assert.Equal(t, "Run the build.", chunks[1].Text)
	assert.Equal(t, 3, chunks[1].Start)
	assert.Equal(t, "It deploys the image.", chunks[2].Text)
	assert.Equal(t, 3, chunks[2].Start)
	assert.Equal(t, 4, chunks[2].End)
	assert.Equal(t, "- one item", chunks[3].Text)
	assert.Equal(t, 6, chunks[3].Start)
	assert.Equal(t, "- another", chunks[4].Text)
	assert.Equal(t, 7, chunks[4].Start)
}

// A full stop inside an abbreviation or a number continues the sentence, and
// a fenced block and a table are chunks of their own.
func TestMarkdownChunks_Stops(t *testing.T) {
	t.Parallel()
	chunks := markdownChunks("Use e.g. curl 1.5 times. Then stop.\n\n```\nrun. this.\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |\n")
	assert.Len(t, chunks, 4)
	assert.Equal(t, "Use e.g. curl 1.5 times.", chunks[0].Text)
	assert.Equal(t, "Then stop.", chunks[1].Text)
	assert.Equal(t, 1, chunks[1].Start)
	assert.Equal(t, "```\nrun. this.\n```", chunks[2].Text)
	assert.Equal(t, 3, chunks[2].Start)
	assert.Contains(t, chunks[3].Text, "| a | b |")
	assert.Equal(t, 7, chunks[3].Start)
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
