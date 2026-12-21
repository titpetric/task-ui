//go:build integration

package api_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/app/api"
	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/integration/git"
	"github.com/titpetric/task-ui/internal/access"
)

// apiRepo is a checkout of the catalogue, with a bare remote it pushes to.
type apiRepo struct {
	t       *testing.T
	dir     string
	remote  string
	user    *model.User
	handler http.Handler
}

func apiGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %s: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// newAPIRepo writes a checkout with a commit, a remote, and the folder page's API in front of it.
func newAPIRepo(t *testing.T) *apiRepo {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "demo")
	remote := filepath.Join(root, "remote.git")
	if out, err := exec.Command("git", "init", "-q", "--bare", remote).CombinedOutput(); err != nil {
		t.Fatalf("git init --bare: %s: %s", err, out)
	}
	apiGit(t, root, "init", "-q", "-b", "main", dir)
	apiGit(t, dir, "config", "user.name", "Task UI")
	apiGit(t, dir, "config", "user.email", "task-ui@example.com")
	apiGit(t, dir, "remote", "add", "origin", remote)
	for name, body := range map[string]string{"notes.txt": "one\n", ".gitignore": "out/\n", ".env": "TOKEN=1\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	apiGit(t, dir, "add", "-A")
	apiGit(t, dir, "commit", "-q", "-m", "notes")
	apiGit(t, dir, "push", "-q", "-u", "origin", "main")

	catalogue := catalogue{"demo": {ID: "demo", Title: "Demo", Dir: dir}}
	user := &model.User{Name: "root", Role: model.RoleAdmin}
	return &apiRepo{
		t:       t,
		dir:     dir,
		remote:  remote,
		user:    user,
		handler: api.New(api.Options{Catalogue: catalogue, Root: root, Git: &git.Git{}}).Routes(),
	}
}

func (r *apiRepo) call(method, path, body string) *httptest.ResponseRecorder {
	r.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req = req.WithContext(access.WithUser(req.Context(), r.user))
	rec := httptest.NewRecorder()
	r.handler.ServeHTTP(rec, req)
	return rec
}

// save writes a file the way the editor does: the whole file and the message
// its change is committed with.
func (r *apiRepo) save(path, content, message string) *httptest.ResponseRecorder {
	r.t.Helper()
	body, err := json.Marshal(map[string]any{"content": content, "message": message})
	if err != nil {
		r.t.Fatal(err)
	}
	return r.call(http.MethodPut, path, string(body))
}

func TestFileWriteAndPush(t *testing.T) {
	r := newAPIRepo(t)

	body, _ := json.Marshal(map[string]any{"folder": "demo"})
	rec := r.call(http.MethodPost, "/files/push", string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("push: %d: %s", rec.Code, rec.Body.String())
	}

	rec = r.save("/files/demo/notes.txt", "two\n", "notes: count to two")
	if rec.Code != http.StatusOK {
		t.Fatalf("write: %d: %s", rec.Code, rec.Body.String())
	}
	answer := map[string]any{}
	if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if answer["committed"] != true || answer["commit"] == "" {
		t.Fatalf("the write did not commit: %s", rec.Body.String())
	}
	if data, err := os.ReadFile(filepath.Join(r.dir, "notes.txt")); err != nil || string(data) != "two\n" {
		t.Fatalf("the file holds %q: %v", data, err)
	}
	if subject := apiGit(t, r.dir, "log", "-1", "--format=%s"); subject != "notes: count to two" {
		t.Fatalf("the commit subject is %q", subject)
	}
	if author := apiGit(t, r.dir, "log", "-1", "--format=%an <%ae>"); author != "root <root@task-ui>" {
		t.Fatalf("the commit author is %q", author)
	}

	// A config dot file is editable, an env file is not.
	if rec := r.save("/files/demo/.gitignore", "build/\n", "ignore the build directory"); rec.Code != http.StatusOK {
		t.Fatalf(".gitignore: %d: %s", rec.Code, rec.Body.String())
	}
	if rec := r.save("/files/demo/.env", "TOKEN=2\n", "rotate the token"); rec.Code != http.StatusNotFound {
		t.Fatalf(".env: %d: %s", rec.Code, rec.Body.String())
	}

	// A change is not written without the message that describes it.
	if rec := r.save("/files/demo/notes.txt", "three\n", "  "); rec.Code != http.StatusBadRequest {
		t.Fatalf("no message: %d: %s", rec.Code, rec.Body.String())
	}
	if data, err := os.ReadFile(filepath.Join(r.dir, "notes.txt")); err != nil || string(data) != "two\n" {
		t.Fatalf("a refused save wrote the file: %q: %v", data, err)
	}

	// A raw read answers the file itself, for the editor to open.
	rec = r.call(http.MethodGet, "/files/demo/.gitignore?raw", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "build/\n" {
		t.Fatalf("raw: %d: %q", rec.Code, rec.Body.String())
	}

	rec = r.call(http.MethodPost, "/files/push", string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("push after the edits: %d: %s", rec.Code, rec.Body.String())
	}
	if subject := apiGit(t, r.remote, "log", "-1", "--format=%s", "main"); subject != "ignore the build directory" {
		t.Fatalf("the remote's subject is %q", subject)
	}
}

func TestFileWriteRefusesBinary(t *testing.T) {
	r := newAPIRepo(t)
	rec := r.save("/files/demo/notes.txt", "one\x00two", "a binary file")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("binary: %d: %s", rec.Code, rec.Body.String())
	}
	if rec := r.save("/files/demo/missing.txt", "x", "a file that is not there"); rec.Code != http.StatusOK {
		t.Fatalf("a new file: %d: %s", rec.Code, rec.Body.String())
	}
	if data, err := os.ReadFile(filepath.Join(r.dir, "missing.txt")); err != nil || string(data) != "x" {
		t.Fatalf("the new file holds %q: %v", data, err)
	}
	if rec := r.save("/files/demo/../secret", "x", "a path out of the folder"); rec.Code != http.StatusNotFound {
		t.Fatalf("a path out of the folder: %d", rec.Code)
	}
	if rec := r.call(http.MethodPut, "/files/demo/notes.txt", "two\n"); rec.Code != http.StatusBadRequest {
		t.Fatalf("a body that is not the editor's JSON: %d: %s", rec.Code, rec.Body.String())
	}
}

func TestFileUploadFolderAndDelete(t *testing.T) {
	r := newAPIRepo(t)

	if rec := r.call(http.MethodPost, "/files/folders/demo/docs", "{}"); rec.Code != http.StatusCreated {
		t.Fatalf("new folder: %d: %s", rec.Code, rec.Body.String())
	}
	if info, err := os.Stat(filepath.Join(r.dir, "docs")); err != nil || !info.IsDir() {
		t.Fatalf("the folder is missing: %v", err)
	}

	body, _ := json.Marshal(map[string]any{
		"content_base64": base64.StdEncoding.EncodeToString([]byte{0, 1, 2}),
		"message":        "upload the bytes",
	})
	if rec := r.call(http.MethodPut, "/files/demo/docs/blob.bin", string(body)); rec.Code != http.StatusOK {
		t.Fatalf("upload: %d: %s", rec.Code, rec.Body.String())
	}
	if data, err := os.ReadFile(filepath.Join(r.dir, "docs", "blob.bin")); err != nil || string(data) != "\x00\x01\x02" {
		t.Fatalf("the upload holds %q: %v", data, err)
	}

	if rec := r.save("/files/demo/docs/new.txt", "hello\n", "add the note"); rec.Code != http.StatusOK {
		t.Fatalf("new file: %d: %s", rec.Code, rec.Body.String())
	}

	body, _ = json.Marshal(map[string]any{"message": "delete the directory"})
	if rec := r.call(http.MethodDelete, "/files/demo/docs", string(body)); rec.Code != http.StatusOK {
		t.Fatalf("delete: %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(r.dir, "docs")); !os.IsNotExist(err) {
		t.Fatalf("the directory still exists: %v", err)
	}
	if subject := apiGit(t, r.dir, "log", "-1", "--format=%s"); subject != "delete the directory" {
		t.Fatalf("the commit subject is %q", subject)
	}

	if rec := r.call(http.MethodDelete, "/files/demo/.env", string(body)); rec.Code != http.StatusNotFound {
		t.Fatalf("delete sealed: %d: %s", rec.Code, rec.Body.String())
	}
	if rec := r.call(http.MethodDelete, "/files/demo/missing", string(body)); rec.Code != http.StatusNotFound {
		t.Fatalf("delete missing: %d: %s", rec.Code, rec.Body.String())
	}
}
