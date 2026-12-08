package ask

import (
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A document's path is its root's folder prefix and its path in that tree, and the bare path under no prefix.
func TestRoot(t *testing.T) {
	t.Parallel()
	root := Root{Workspace: "malta", Project: "deploy", Prefix: "malta/deploy", Dir: "/data/malta/tree/deploy/tree"}
	assert.Equal(t, "malta/deploy/README.md", joinPath(root.Prefix, "README.md"))
	assert.Equal(t, "README.md", joinPath("", "README.md"))
}
