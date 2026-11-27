package folder

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/titpetric/task-ui/app/model"
)

// ScanWorkspaces returns the named workspaces and every directory under root that holds a home or a src.
func ScanWorkspaces(root string, named []string) []string {
	out := append([]string{}, named...)
	seen := make(map[string]bool, len(named))
	for _, name := range named {
		seen[name] = true
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return out
	}
	var found []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || seen[name] || name == Home || name == Src || !ValidID(name) || model.IsReserved(name) {
			continue
		}
		if isDir(filepath.Join(root, name, Home)) || isDir(filepath.Join(root, name, Src)) {
			found = append(found, name)
		}
	}
	sort.Strings(found)
	return append(out, found...)
}
