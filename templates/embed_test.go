package templates_test

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/titpetric/task-ui/templates"
)

// want is every file a rendered agent-data tree holds, under its kind.
var want = []string{
	"AGENTS.md",
	"actions/AGENTS.md",
	"artifacts/.gitkeep",
	"index/AGENTS.md",
	"index/tree.md",
	"memory/AGENTS.md",
	"memory/progress.md",
	"optim/AGENTS.md",
	"prompts/AGENTS.md",
	"prompts/TOOLS.md",
	"prompts/context.md",
	"scratchpad/.gitkeep",
	"state/spec.md",
	"tools/.gitkeep",
	"tools/lint/AGENTS.md",
	"wiki/AGENTS.md",
	"wiki/README.md",
	"wiki/design/task-ui.md",
}

// managed is the first line of every AGENTS.md a workspace or project gets.
const managed = "Managed by task-ui. Do not edit any AGENTS.md file."

func TestFS(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"workspace", "project"} {
		kind := kind
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			got := files(t, kind)
			if !slices.Equal(got, want) {
				t.Fatalf("%s files:\n got %v\nwant %v", kind, got, want)
			}
			for _, name := range got {
				check(t, kind, name)
			}
		})
	}
}

// files returns every file of a template tree, relative to agent-data.
func files(t *testing.T, kind string) []string {
	t.Helper()
	var out []string
	root := path.Join(kind, "agent-data")
	err := fs.WalkDir(templates.FS, root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		out = append(out, strings.TrimPrefix(name, root+"/"))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

// check refuses a file a template must not carry, and an AGENTS.md without the managed line.
func check(t *testing.T, kind, name string) {
	t.Helper()
	lower := strings.ToLower(path.Base(name))
	if lower == "skills.md" || lower == "claude.md" || lower == ".gitignore" {
		t.Fatalf("%s/%s: a template holds no %s", kind, name, lower)
	}
	if path.Base(name) != "AGENTS.md" {
		return
	}
	body, err := fs.ReadFile(templates.FS, path.Join(kind, "agent-data", name))
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(body), "\n")
	if !strings.Contains(first, managed) {
		t.Fatalf("%s/%s: first line %q does not carry %q", kind, name, first, managed)
	}
}
