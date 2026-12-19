package runner

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/task-ui/feature/skills"
	"github.com/titpetric/task-ui/internal/folder"
)

// contextFiles are the prompt files of a home that a run's system text appends, in read order.
var contextFiles = []string{"AGENTS.md", "prompts/context.md", "prompts/TOOLS.md"}

// homeKept are the shared caches, registry logins and Claude settings a run keeps in the server's home.
var homeKept = []struct{ name, path string }{
	{"DOCKER_CONFIG", ".docker"},
	{"CLAUDE_CONFIG_DIR", ".claude"},
	{"XDG_CACHE_HOME", ".cache"},
	{"GOPATH", "go"},
}

// HomeEnv returns HOME, TASK_UI_HOME, ATKINS_DB and the kept variables
// for a run with HOME at home, from environ; nil for no home.
func HomeEnv(environ []string, home string) []string {
	if home == "" {
		return nil
	}
	server := lookup(environ, "HOME")
	env := []string{}
	if server != "" {
		for _, kept := range homeKept {
			if lookup(environ, kept.name) == "" {
				env = append(env, kept.name+"="+filepath.Join(server, filepath.FromSlash(kept.path)))
			}
		}
	}
	return append(env, "HOME="+home, "TASK_UI_HOME="+home, "ATKINS_DB="+skills.AtkinsDB(home, server))
}

// ContextEnv returns TASK_UI_SYSTEM_CONTEXT with the prompt files of homes joined in order; none when all are empty.
func ContextEnv(homes ...string) []string {
	var parts []string
	seen := map[string]bool{}
	for _, home := range homes {
		if home == "" || seen[home] {
			continue
		}
		seen[home] = true
		for _, name := range contextFiles {
			body, err := os.ReadFile(filepath.Join(home, filepath.FromSlash(name)))
			if err != nil {
				continue
			}
			if text := strings.TrimSpace(string(body)); text != "" {
				parts = append(parts, text)
			}
		}
	}
	if len(parts) == 0 {
		return nil
	}
	return []string{"TASK_UI_SYSTEM_CONTEXT=" + strings.Join(parts, "\n\n")}
}

// ProjectHome returns the project context under the nearest checkout in repo, "" when none is there.
func ProjectHome(dir string) string {
	for d := filepath.Clean(dir); ; {
		parent := filepath.Dir(d)
		if parent == d {
			return ""
		}
		if filepath.Base(parent) == folder.Src {
			home := filepath.Join(filepath.Dir(parent), folder.Home, filepath.Base(d))
			if isDir(home) {
				return home
			}
		}
		d = parent
	}
}

// isDir reports whether path is a directory.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// lookup returns a variable of environ, the last one set winning, as it does for a process.
func lookup(environ []string, name string) string {
	value := ""
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok && k == name {
			value = v
		}
	}
	return value
}
