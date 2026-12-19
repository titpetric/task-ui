package app

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/phpfront"
)

// Backups lists whole-instance backup archives for an admin, newest first.
func (h *FrontHost) Backups(ctx context.Context) []phpfront.BackupFile {
	user := access.UserFrom(ctx)
	if user == nil || !user.CanAdmin() || h.Config == nil || h.Config.DataDir == "" {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(h.Config.DataDir, "backups"))
	if err != nil {
		return nil
	}
	out := []phpfront.BackupFile{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, "task-ui-") || !strings.HasSuffix(name, ".tgz") {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		out = append(out, phpfront.BackupFile{Name: name, Size: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	return out
}
