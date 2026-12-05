package api

import "testing"

// The editor refuses the files task-ui renders and writes any other.
func TestManagedFile(t *testing.T) {
	t.Parallel()
	for _, rel := range []string{"AGENTS.md", "prompts/AGENTS.md", "wiki/design/AGENTS.md", "SKILLS.md", ".atkins/skills/SKILLS.md"} {
		if !managedFile(rel) {
			t.Fatalf("%s is managed", rel)
		}
	}
	for _, rel := range []string{"context.md", "prompts/context.md", "TOOLS.md", "wiki/README.md"} {
		if managedFile(rel) {
			t.Fatalf("%s is editable", rel)
		}
	}
}
