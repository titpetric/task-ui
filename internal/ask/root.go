package ask

// Root is a tree an index reads: the workspace and project it belongs to, the file folder its documents open under, the directory on disk and subdirectories to skip.
type Root struct {
	Workspace string
	Project   string
	Prefix    string
	Dir       string
	Exclude   []string
}

// joinPath returns a document's path: its root's folder prefix and its path in that tree.
func joinPath(prefix, rel string) string {
	if prefix == "" {
		return rel
	}
	return prefix + "/" + rel
}
