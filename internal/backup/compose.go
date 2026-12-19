package backup

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// composeFiles are the file names a docker compose deployment uses.
var composeFiles = map[string]bool{
	"compose.yml": true, "compose.yaml": true, "docker-compose.yml": true, "docker-compose.yaml": true,
}

// skippedComposeDirs are directories a compose discovery does not walk.
var skippedComposeDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "artifacts": true, "recordings": true,
}

// DiscoverCompose returns the compose files found under dir, sorted.
func DiscoverCompose(dir string) []string {
	if dir == "" {
		return nil
	}
	var out []string
	_ = filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if file != dir && skippedComposeDirs[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type().IsRegular() && composeFiles[strings.ToLower(entry.Name())] {
			out = append(out, file)
		}
		return nil
	})
	sort.Strings(out)
	return out
}
