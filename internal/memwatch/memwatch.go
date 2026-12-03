// Package memwatch stops a process group before the kernel takes the machine down.
//
// The OOM killer names no process and leaves no stack: it picks the largest one
// only once memory is gone. This reads the group's resident size first and calls
// Kill while there is still room. It counts resident bytes, not virtual size: a
// node or Go process reserves far more address space than it touches.
package memwatch

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// DefaultEvery is how often a group is read when nothing says otherwise.
const DefaultEvery = 250 * time.Millisecond

// Options is what a watcher does.
type Options struct {
	// Pgid is the process group id to watch: a process started with Setsid,
	// or on a pty, has pid equal to pgid.
	Pgid int
	// Limit is the resident size in bytes that ends the group; zero or less
	// watches nothing.
	Limit int64
	// Every is how often memory is read, DefaultEvery by default.
	Every time.Duration
	// Kill runs once, from the watcher goroutine, with the reading over the
	// limit and the limit. It must return promptly.
	Kill func(rss, limit uint64)
}

// Watch reports the stop function and whether it watched.
// It refuses the caller's own group and any pid that is not its own group
// leader, so a kill can never reach the server or the test process.
func Watch(o Options) (stop func(), started bool) {
	if o.Limit <= 0 || o.Pgid <= 1 || o.Pgid == syscall.Getpgrp() {
		return func() {}, false
	}
	if pgid, err := syscall.Getpgid(o.Pgid); err != nil || pgid != o.Pgid {
		return func() {}, false
	}
	if _, err := os.Stat("/proc/self/statm"); err != nil {
		return func() {}, false
	}
	if o.Every <= 0 {
		o.Every = DefaultEvery
	}
	if o.Kill == nil {
		o.Kill = func(uint64, uint64) {}
	}
	w := &watcher{o: o, done: make(chan struct{}), stopped: make(chan struct{})}
	go w.run()
	return w.stop, true
}

// watcher is one running watch.
type watcher struct {
	o       Options
	once    sync.Once
	done    chan struct{}
	stopped chan struct{}
}

// run reads the group every interval until it passes the limit or is stopped.
func (w *watcher) run() {
	defer close(w.stopped)
	tick := time.NewTicker(w.o.Every)
	defer tick.Stop()
	for {
		if rss, err := GroupRSS(w.o.Pgid); err == nil && rss > uint64(w.o.Limit) {
			w.o.Kill(rss, uint64(w.o.Limit))
			return
		}
		select {
		case <-w.done:
			return
		case <-tick.C:
		}
	}
}

// stop ends the watch and waits for its goroutine.
func (w *watcher) stop() {
	w.once.Do(func() {
		close(w.done)
		<-w.stopped
	})
}

// GroupRSS returns the resident bytes held by every process whose process
// group is pgid. It reports an error only when /proc cannot be read.
func GroupRSS(pgid int) (uint64, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, err
	}
	var total uint64
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		stat, err := os.ReadFile("/proc/" + entry.Name() + "/stat")
		if err != nil {
			continue
		}
		if group, ok := pgrp(stat); !ok || group != pgid {
			continue
		}
		total += rss(pid)
	}
	return total, nil
}

// pgrp reads the process group from a /proc/<pid>/stat line, after the last ')'.
func pgrp(stat []byte) (int, bool) {
	at := bytes.LastIndexByte(stat, ')')
	if at < 0 || at+1 >= len(stat) {
		return 0, false
	}
	fields := strings.Fields(string(stat[at+1:]))
	// fields[0] is the state, fields[1] the parent pid, fields[2] the group.
	if len(fields) < 3 {
		return 0, false
	}
	group, err := strconv.Atoi(fields[2])
	return group, err == nil
}

// ProcessRSS returns the resident bytes of one process, zero when it is gone.
func ProcessRSS(pid int) uint64 {
	if pid <= 0 {
		return 0
	}
	return rss(pid)
}

// FormatSize writes a byte count the way a limit is written.
func FormatSize(n uint64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2fGiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.0fMiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0fKiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}

// rss reads a process's resident bytes from field 2 of /proc/<pid>/statm.
func rss(pid int) uint64 {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/statm")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) < 2 {
		return 0
	}
	pages, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return 0
	}
	return pages * uint64(os.Getpagesize())
}
