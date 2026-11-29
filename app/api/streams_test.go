package api_test

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	chi "github.com/go-chi/chi/v5"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
	"github.com/titpetric/task-ui/internal/folder"
)

// sourceFile writes a file of a test checkout.
func sourceFile(t *testing.T, dir, name, body string, mode os.FileMode) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

// archiveEntries reads the headers of a gzipped tar, by name.
func archiveEntries(t *testing.T, body io.Reader) map[string]*tar.Header {
	t.Helper()
	zipped, err := gzip.NewReader(body)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*tar.Header{}
	reader := tar.NewReader(zipped)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		out[header.Name] = header
	}
}

// TestHandlers_Streams mounts the byte streams the front end links to.
func TestHandlers_Streams(t *testing.T) {
	h := api.New(api.Options{})
	r := chi.NewRouter()
	h.Streams(r)

	req := httptest.NewRequest(http.MethodGet, "/artifacts/missing.tgz", nil)
	req = req.WithContext(access.WithUser(req.Context(), &model.User{Name: "root", Role: model.RoleAdmin}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing archive: %d, want 404", rec.Code)
	}
}

// TestHandlers_StreamFolderArchive writes a directory of a checkout as a source archive.
func TestHandlers_StreamFolderArchive(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "demo")
	sourceFile(t, dir, "redesign-v3/index.html", "<h1>hi</h1>\n", 0o644)
	sourceFile(t, dir, "redesign-v3/run.sh", "#!/bin/sh\necho ok\n", 0o755)
	sourceFile(t, dir, "redesign-v3/.gitignore", "out/\n", 0o644)
	sourceFile(t, dir, "redesign-v3/sub/notes.txt", "notes\n", 0o644)
	sourceFile(t, dir, "redesign-v3/.claude/CLAUDE.md", "notes\n", 0o644)
	sourceFile(t, dir, "redesign-v3/.env", "TOKEN=1\n", 0o644)
	sourceFile(t, dir, "redesign-v3/.claude/.secret", "secret\n", 0o644)
	sourceFile(t, dir, "redesign-v3/.git/config", "[core]\n", 0o644)

	h := api.New(api.Options{Catalogue: catalogue{"demo": &folder.Folder{ID: "demo", Dir: dir}}})
	req := httptest.NewRequest(http.MethodGet, "/f/demo/redesign-v3.tgz", nil)
	req = req.WithContext(access.WithUser(req.Context(), &model.User{Name: "root", Role: model.RoleAdmin}))
	rec := httptest.NewRecorder()
	h.StreamFolderArchive(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("archive: %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/gzip" {
		t.Errorf("Content-Type = %q, want application/gzip", got)
	}
	if got := rec.Header().Get("Content-Disposition"); !strings.Contains(got, `filename="demo-redesign-v3.tgz"`) {
		t.Errorf("Content-Disposition = %q, want the workspace, project and folder in the name", got)
	}

	entries := archiveEntries(t, rec.Body)
	want := []string{
		"redesign-v3/.claude/CLAUDE.md",
		"redesign-v3/.gitignore",
		"redesign-v3/index.html",
		"redesign-v3/run.sh",
		"redesign-v3/sub/notes.txt",
	}
	if len(entries) != len(want) {
		t.Fatalf("entries = %v, want %v", entries, want)
	}
	for _, name := range want {
		if _, ok := entries[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	if entries["redesign-v3/run.sh"].Mode&0o100 == 0 {
		t.Error("run.sh lost its executable bit")
	}

	for _, name := range []string{"redesign-v3/.env", "redesign-v3/.claude/.secret", "redesign-v3/.git/config"} {
		if _, ok := entries[name]; ok {
			t.Errorf("%s is sealed and belongs in no archive", name)
		}
	}

	missing := httptest.NewRequest(http.MethodGet, "/f/demo/missing.tgz", nil)
	missing = missing.WithContext(access.WithUser(missing.Context(), &model.User{Name: "root", Role: model.RoleAdmin}))
	rec = httptest.NewRecorder()
	h.StreamFolderArchive(rec, missing)
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing directory: %d, want 404", rec.Code)
	}
}
