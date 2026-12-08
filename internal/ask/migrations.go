package ask

import (
	"embed"
	"io/fs"
)

//go:embed schema/*.up.sql
var migrations embed.FS

// Migrations returns the tables this package owns: documents, chunks, vectors, symbols and refs.
func Migrations() fs.FS {
	return migrations
}
