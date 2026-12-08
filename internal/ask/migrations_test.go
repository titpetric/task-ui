package ask

import (
	"io/fs"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// TestMigrations holds the ask tables, one file each.
func TestMigrations(t *testing.T) {
	t.Parallel()
	names, err := fs.Glob(Migrations(), "schema/*.up.sql")
	assert.NoError(t, err)
	assert.Equal(t, []string{
		"schema/ask_chunk.up.sql",
		"schema/ask_chunk_vec.up.sql",
		"schema/ask_doc.up.sql",
		"schema/ask_doc_root.up.sql",
		"schema/ask_root.up.sql",
		"schema/ask_symbol.up.sql",
		"schema/ask_symbol_edge.up.sql",
		"schema/ask_symbol_ref.up.sql",
	}, names)
}
