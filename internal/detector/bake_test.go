package detector

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestBakeDetector(t *testing.T) {
	dir := t.TempDir()
	if (bakeDetector{}).Detect(dir) != nil {
		t.Fatal("no docker-bake.hcl, yet a source")
	}
	write(t, filepath.Join(dir, "docker-bake.hcl"), `group "default" { targets = ["app"] }`)
	source := (bakeDetector{}).Detect(dir)
	if source == nil || source.Kind != BakeKind || source.File != "docker-bake.hcl" {
		t.Fatalf("bake: %+v", source)
	}
	if len(source.Targets) != 2 {
		t.Fatalf("targets: %+v", source.Targets)
	}
	if build := source.Targets[0]; build.Name != "build" || !slices.Equal(build.Args, []string{"-f", "docker-bake.hcl"}) {
		t.Fatalf("build: %+v", build)
	}
	if push := source.Targets[1]; push.Name != "push" || !slices.Equal(push.Args, []string{"-f", "docker-bake.hcl", "--push"}) {
		t.Fatalf("push: %+v", push)
	}
}
