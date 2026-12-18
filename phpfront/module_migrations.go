package phpfront

import (
	"embed"
	"io/fs"
)

//go:embed schema/*.up.sql
var migrations embed.FS

// ModuleMigrations returns the instance's tables as the one baseline under schema/.
func ModuleMigrations() fs.FS {
	return migrations
}
