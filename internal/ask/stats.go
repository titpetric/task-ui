package ask

// Stats counts what an index run read and wrote.
type Stats struct {
	Files   int
	Changed int
	Removed int
	Chunks  int
	Symbols int
}
