package search

import (
	"embed"
	"io/fs"
)

//go:embed schema/*.up.sql
var migrations embed.FS

// Migrations returns the tables this package owns: documents, sections and terms.
func Migrations() fs.FS {
	return migrations
}
