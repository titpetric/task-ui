package ask

// Hit is a chunk a question matched, with where it came from and its similarity.
type Hit struct {
	Path       string
	Line       int
	Text       string
	IngestedAt string
	Score      float64
}
