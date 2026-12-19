package folder

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/titpetric/task-ui/app/model"
)

// Home is the context category directory of a workspace, the HOME of its runs and the parent of project contexts.
const Home = "agent-data"

// Src is the repo category directory holding a workspace's project checkouts.
const Src = "repo"

// Reserved reports a name that is task-ui's own: agent-data, repo, internal or _.
func Reserved(name string) bool {
	return name == Home || name == Src || model.IsReserved(name)
}

// WorkspaceDir returns the directory of a workspace: the root for _, else its folder below it.
func WorkspaceDir(root, workspace string) string {
	if workspace == "" || workspace == model.Default {
		return root
	}
	return filepath.Join(root, filepath.FromSlash(workspace))
}

// AgentDataDir returns the context directory of a workspace, the HOME of its runs.
func AgentDataDir(root, workspace string) string {
	return filepath.Join(WorkspaceDir(root, workspace), Home)
}

// HomeDir returns the context directory of a workspace, the HOME of its runs.
func HomeDir(root, workspace string) string {
	return AgentDataDir(root, workspace)
}

// TreeDir returns the repo directory holding a workspace's project checkouts.
func TreeDir(root, workspace string) string {
	return filepath.Join(WorkspaceDir(root, workspace), Src)
}

// SrcDir returns the repo directory holding a workspace's project checkouts.
func SrcDir(root, workspace string) string {
	return TreeDir(root, workspace)
}

// ProjectRootDir returns a project's context directory under the workspace's agent-data category.
func ProjectRootDir(root, workspace, project string) string {
	top, _, _ := strings.Cut(project, "/")
	return filepath.Join(AgentDataDir(root, workspace), filepath.FromSlash(top))
}

// ProjectCheckoutDir returns a project's checkout, or a folder inside it, retaining the project directory name.
func ProjectCheckoutDir(root, workspace, project string) string {
	top, rest, _ := strings.Cut(project, "/")
	dir := filepath.Join(SrcDir(root, workspace), filepath.FromSlash(top))
	if rest != "" {
		dir = filepath.Join(dir, filepath.FromSlash(rest))
	}
	return dir
}

// ProjectDir returns a project's checkout, or a folder inside it, of a workspace.
func ProjectDir(root, workspace, project string) string {
	return ProjectCheckoutDir(root, workspace, project)
}

// ProjectAgentDataDir returns a project's context directory under the workspace's agent-data category.
func ProjectAgentDataDir(root, workspace, project string) string {
	return ProjectRootDir(root, workspace, project)
}

// BareRepoDir returns the bare repository task-ui keeps for a workspace, w, or a project, p.
func BareRepoDir(data, prefix, id string) string {
	return filepath.Join(data, "internal", "git", prefix+id+".git")
}

// HomeID returns the folder ID of a workspace's context: agent-data for _, else <workspace>/agent-data.
func HomeID(workspace string) string {
	if workspace == "" || workspace == model.Default {
		return Home
	}
	return workspace + "/" + Home
}

// IsHome reports whether a folder ID is a workspace's context or a directory inside it.
func IsHome(named []string, id string) bool {
	_, rel := Split(named, id)
	return rel == Home || strings.HasPrefix(rel, Home+"/")
}

// Split returns the workspace of a folder ID and the ID's path relative to it: "" for the workspace itself.
func Split(named []string, id string) (string, string) {
	id = strings.Trim(id, "/")
	if id == "" || id == model.Default {
		return model.Default, ""
	}
	top, rest, _ := strings.Cut(id, "/")
	if slices.Contains(named, top) {
		return top, rest
	}
	return model.Default, id
}

// Join returns the folder ID of a path relative to a workspace: the workspace's own ID for "".
func Join(workspace, rel string) string {
	if workspace == "" || workspace == model.Default {
		if rel == "" {
			return model.Default
		}
		return rel
	}
	if rel == "" {
		return workspace
	}
	return workspace + "/" + rel
}

// Dir returns the directory of a folder ID: repo for the workspace, agent-data for its home, else the project checkout.
func Dir(root string, named []string, id string) string {
	workspace, rel := Split(named, id)
	switch {
	case rel == "":
		return SrcDir(root, workspace)
	case rel == Home || strings.HasPrefix(rel, Home+"/"):
		return filepath.Join(WorkspaceDir(root, workspace), filepath.FromSlash(rel))
	}
	return ProjectCheckoutDir(root, workspace, rel)
}

// ID returns the folder ID of a directory under the root, Dir's inverse: false for a workspace directory or a stray path.
func ID(root string, named []string, dir string) (string, bool) {
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	workspace := model.Default
	if slices.Contains(named, parts[0]) {
		workspace, parts = parts[0], parts[1:]
	}
	if len(parts) == 0 {
		return "", false
	}
	switch parts[0] {
	case Home:
		return Join(workspace, strings.Join(parts, "/")), true
	case Src:
		if len(parts) == 1 {
			return Join(workspace, ""), true
		}
		return Join(workspace, strings.Join(parts[1:], "/")), true
	}
	return "", false
}

// Workspace returns the workspace a directory under the root belongs to by its folder, else _.
func Workspace(root string, named []string, dir string) (string, bool) {
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	top, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
	if slices.Contains(named, top) {
		return top, true
	}
	return model.Default, true
}

// Ensure makes the context and repo category directories of a workspace.
func Ensure(root, workspace string) error {
	for _, dir := range []string{AgentDataDir(root, workspace), SrcDir(root, workspace)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}
