package api

import (
	"testing"

	"github.com/titpetric/task-ui/internal/folder"
)

func TestJobIn(t *testing.T) {
	f := &folder.Folder{ID: "app", Dir: t.TempDir(), Jobs: []*folder.Job{{ID: "build", Name: "build"}}}
	got, job, at, problem := jobIn(f, "", "build")
	if got != f || job == nil || job.ID != "build" || at != "" || problem != "" {
		t.Fatalf("job: %+v %+v %q %q", got, job, at, problem)
	}
	if _, _, _, problem := jobIn(nil, "", "build"); problem != "no such folder" {
		t.Fatalf("nil folder: %q", problem)
	}
	if _, _, _, problem := jobIn(f, "missing", "build"); problem != "no such directory" {
		t.Fatalf("missing dir: %q", problem)
	}
	if _, _, _, problem := jobIn(f, "", "missing"); problem != "no such job" {
		t.Fatalf("missing job: %q", problem)
	}
}
