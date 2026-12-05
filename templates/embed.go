// Package templates holds the agent-data files a workspace or a project starts with.
package templates

import (
	"embed"
)

// FS holds the workspace and project agent-data trees under those names.
//
//go:embed all:workspace all:project
var FS embed.FS
