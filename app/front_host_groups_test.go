package app

import (
	"testing"

	"github.com/titpetric/task-ui/internal/folder"
)

func TestFrontDepends(t *testing.T) {
	build := &folder.Job{ID: "build", Name: "build"}
	test := &folder.Job{ID: "test", Name: "test"}
	test.DependsOn = []string{"build", "missing"}
	f := &folder.Folder{ID: "app", Jobs: []*folder.Job{build, test}}

	deps := frontDepends(f, test)
	if len(deps) != 2 {
		t.Fatalf("deps: %+v", deps)
	}
	if deps[0].Text != "build" || !deps[0].Found || deps[0].ID != "build" {
		t.Fatalf("build: %+v", deps[0])
	}
	if deps[1].Text != "missing" || deps[1].Found {
		t.Fatalf("missing: %+v", deps[1])
	}
	if frontDepends(nil, test) != nil || frontDepends(f, nil) != nil {
		t.Fatal("a nil folder or job has no deps")
	}
}

// A dependency resolves through a job's name, not only its ID.
func TestFrontDepends_Alias(t *testing.T) {
	build := &folder.Job{ID: "make:build", Name: "build"}
	test := &folder.Job{ID: "test", Name: "test"}
	test.DependsOn = []string{"build"}
	f := &folder.Folder{ID: "app", Jobs: []*folder.Job{build, test}}

	deps := frontDepends(f, test)
	if len(deps) != 1 || !deps[0].Found || deps[0].ID != "make:build" {
		t.Fatalf("alias: %+v", deps)
	}
}
