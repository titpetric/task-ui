package memwatch

import (
	"os"
	"syscall"
	"testing"

	"github.com/titpetric/task-ui/internal/assert"
)

// A stat line's group is field 5, found after the last ')' because comm may
// hold spaces and parentheses.
func TestPgrp(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		stat string
		want int
		ok   bool
	}{
		{"123 (a ) b) S 1 456 789 0 -1", 456, true},
		{"1 (init) R 0 1 1 0 -1", 1, true},
		{"no parentheses here", 0, false},
		{"1 (x) S", 0, false},
	} {
		got, ok := pgrp([]byte(tc.stat))
		assert.EqualValues(t, tc.want, got, tc.stat)
		assert.EqualValues(t, tc.ok, ok, tc.stat)
	}
}

// A size reads in the unit its magnitude names.
func TestFormatSize(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "512B", FormatSize(512))
	assert.Equal(t, "2KiB", FormatSize(2<<10))
	assert.Equal(t, "3MiB", FormatSize(3<<20))
	assert.Equal(t, "6.00GiB", FormatSize(6<<30))
}

// The group reading covers the caller's own group, so no child is started.
func TestGroupRSS(t *testing.T) {
	t.Parallel()
	rss, err := GroupRSS(syscall.Getpgrp())
	assert.NoError(t, err)
	assert.True(t, rss > 0, "the test process is resident")
}

// One process reads its own resident bytes, and a pid that is not there reads zero.
func TestProcessRSS(t *testing.T) {
	t.Parallel()
	assert.True(t, ProcessRSS(os.Getpid()) > 0, "the test process is resident")
	assert.True(t, ProcessRSS(0) == 0, "no pid is no memory")
}

// The watcher refuses the caller's own group, the init process and no limit.
func TestWatch_Refuses(t *testing.T) {
	t.Parallel()
	for _, o := range []Options{
		{Pgid: syscall.Getpgrp(), Limit: 1},
		{Pgid: 1, Limit: 1},
		{Pgid: syscall.Getpgrp(), Limit: 0},
	} {
		stop, started := Watch(o)
		assert.False(t, started, o)
		stop()
	}
}
