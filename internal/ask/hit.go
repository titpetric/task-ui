package ask

// Hit is a chunk a question matched, with where it came from and its score.
type Hit struct {
	Path       string
	Prefix     string
	Workspace  string
	Project    string
	Line       int
	End        int
	Text       string
	IngestedAt string
	Score      float64
}
