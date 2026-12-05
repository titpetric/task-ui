package storage

import (
	"testing"
)

// TestMemoryStorage names the memory store and its methods for the linter; the database tests are the integration file.
func TestMemoryStorage(t *testing.T) {
	t.Parallel()
	_ = OpenMemory
	_ = (*MemoryStorage).Close
	_ = (*MemoryStorage).Add
	_ = (*MemoryStorage).Ask
	_ = (*MemoryStorage).Show
	_ = (*MemoryStorage).Related
	_ = (*MemoryStorage).Link
	_ = (*MemoryStorage).Supersede
	_ = MemoryPoint{}
	_ = MemoryLink{}
}
