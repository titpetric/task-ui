package folder

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/titpetric/task-ui/app/model"
)

// Home is the context directory of a workspace or a project, the HOME of
// its runs and the last segment of its folder ID.
const Home = "agent-data"

// Src is the directory of a workspace's projects.
const Src = "tree"

// Checkout is the directory of a project's source inside the project's
// directory.
const Checkout = "tree"

// Reserved reports a name that is task-ui's own: agent-data, tree, internal or _.
func Reserved(name string) bool {
	return name == Home || name == Src || model.IsReserved(name)
}

// WorkspaceDir returns the directory of a workspace: the root for _, else
// its folder below it.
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

// TreeDir returns the directory that holds a workspace's projects.
func TreeDir(root, workspace string) string {
	return filepath.Join(WorkspaceDir(root, workspace), Src)
}

// SrcDir returns the directory that holds a workspace's projects.
func SrcDir(root, workspace string) string {
	return TreeDir(root, workspace)
}

// ProjectRootDir returns a project's directory: its checkout and its context beside it.
func ProjectRootDir(root, workspace, project string) string {
	top, _, _ := strings.Cut(project, "/")
	return filepath.Join(TreeDir(root, workspace), filepath.FromSlash(top))
}

// ProjectCheckoutDir returns the source directory of a project, or a folder inside it, of a workspace.
func ProjectCheckoutDir(root, workspace, project string) string {
	top, rest, _ := strings.Cut(project, "/")
	dir := filepath.Join(TreeDir(root, workspace), filepath.FromSlash(top), Checkout)
	if rest != "" {
		dir = filepath.Join(dir, filepath.FromSlash(rest))
	}
	return dir
}

// ProjectDir returns the source directory of a project, or a folder inside it, of a workspace.
func ProjectDir(root, workspace, project string) string {
	return ProjectCheckoutDir(root, workspace, project)
}

// ProjectAgentDataDir returns a project's context directory.
func ProjectAgentDataDir(root, workspace, project string) string {
	return filepath.Join(ProjectRootDir(root, workspace, project), Home)
}

// BareRepoDir returns the bare repository task-ui keeps for a workspace, w, or a project, p.
func BareRepoDir(data, prefix, id string) string {
	return filepath.Join(data, "internal", "git", prefix+id+".git")
}

// HomeID returns the folder ID of a workspace's context: agent-data for _, else
// <workspace>/agent-data.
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

// Split returns the workspace of a folder ID and the ID's path relative
// to it: "" for the workspace itself. An ID whose first segment is no
// named workspace belongs to _, where the whole ID is the path.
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

// Join returns the folder ID of a path relative to a workspace: the
// workspace's own ID for "".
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

// Dir returns the directory of a folder ID among the named workspaces: the
// tree for a workspace's own ID, its context for agent-data, and the
// project's checkout for the rest.
func Dir(root string, named []string, id string) string {
	workspace, rel := Split(named, id)
	switch {
	case rel == "":
		return TreeDir(root, workspace)
	case rel == Home || strings.HasPrefix(rel, Home+"/"):
		return filepath.Join(WorkspaceDir(root, workspace), filepath.FromSlash(rel))
	}
	return ProjectCheckoutDir(root, workspace, rel)
}

// ID returns the folder ID of a directory under the root, Dir's inverse:
// false for a directory outside the root, a workspace's directory, or one
// that is neither a context nor a checkout.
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
		if len(parts) >= 3 && parts[2] == Checkout {
			return Join(workspace, strings.Join(append(parts[1:2], parts[3:]...), "/")), true
		}
	}
	return "", false
}

// Workspace returns the workspace a directory under the root belongs to,
// by its folder: a named one whose directory holds dir, else _. False for
// a directory outside the root.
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

// Ensure makes the context and tree directories of a workspace.
func Ensure(root, workspace string) error {
	for _, dir := range []string{AgentDataDir(root, workspace), TreeDir(root, workspace)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}
