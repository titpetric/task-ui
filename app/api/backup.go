package api

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/titpetric/task-ui/internal/access"
)

// backupFile is one whole-instance backup archive on the admin's list.
type backupFile struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
}

// backupDir returns the directory where @backup writes its archives.
func (h *Handlers) backupDir() string {
	if h.opts.Data == "" {
		return ""
	}
	return filepath.Join(h.opts.Data, "backups")
}

// adminBackup reports whether the reader may list or download whole-instance backups.
func adminBackup(w http.ResponseWriter, r *http.Request) bool {
	user := access.UserFrom(r.Context())
	if user == nil || !user.CanAdmin() {
		fail(w, http.StatusForbidden, "only an admin reads the backups")
		return false
	}
	return true
}

// listBackups returns the whole-instance backups newest first.
func (h *Handlers) listBackups(w http.ResponseWriter, r *http.Request) {
	if !adminBackup(w, r) {
		return
	}
	entries, err := os.ReadDir(h.backupDir())
	if err != nil && !os.IsNotExist(err) {
		failErr(w, err)
		return
	}
	files := []backupFile{}
	for _, entry := range entries {
		if entry.IsDir() || backupName(entry.Name()) != entry.Name() {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		files = append(files, backupFile{Name: entry.Name(), Size: info.Size(), Modified: info.ModTime().UTC().Format(time.RFC3339)})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name > files[j].Name })
	writeJSON(w, http.StatusOK, map[string]any{"backups": files})
}

// downloadBackup serves one whole-instance backup as a .tgz attachment.
func (h *Handlers) downloadBackup(w http.ResponseWriter, r *http.Request) {
	if !adminBackup(w, r) {
		return
	}
	name := param(r, "name")
	if backupName(name) != name {
		fail(w, http.StatusNotFound, "no such backup")
		return
	}
	open, err := os.Open(filepath.Join(h.backupDir(), name))
	if err != nil {
		fail(w, http.StatusNotFound, "no such backup")
		return
	}
	defer open.Close()
	info, err := open.Stat()
	if err != nil || !info.Mode().IsRegular() {
		fail(w, http.StatusNotFound, "no such backup")
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(name, `"`, "")+`"`)
	http.ServeContent(w, r, name, info.ModTime(), open)
}

// backupName returns the basename of a valid backup archive name, else "".
func backupName(name string) string {
	if name == "" || filepath.Base(name) != name || strings.Contains(name, "..") {
		return ""
	}
	if !strings.HasPrefix(name, "task-ui-") || !strings.HasSuffix(name, ".tgz") {
		return ""
	}
	return name
}
