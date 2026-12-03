//go:build integration

package memwatch

import (
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/titpetric/task-ui/internal/assert"
)

// A child in a group of its own is resident, so its group reading is positive.
func TestGroupRSS_Child(t *testing.T) {
	t.Parallel()
	pid := setsidChild(t)
	var rss uint64
	for i := 0; i < 100; i++ {
		got, err := GroupRSS(pid)
		assert.NoError(t, err)
		if got > 0 {
			rss = got
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	assert.True(t, rss > 0, "a running child holds resident memory")
}

// A one byte limit fires at the first reading over it and stops after firing.
func TestWatch_Kills(t *testing.T) {
	t.Parallel()
	pid := setsidChild(t)
	fired := make(chan uint64, 1)
	stop, started := Watch(Options{Pgid: pid, Limit: 1, Every: time.Millisecond, Kill: func(rss, _ uint64) { fired <- rss }})
	assert.True(t, started)
	defer stop()
	select {
	case rss := <-fired:
		assert.True(t, rss > 1, "the reading is over the limit")
	case <-time.After(2 * time.Second):
		t.Fatal("no reading over a one byte limit")
	}
	stop()
}

// A child in the caller's group is not its own leader, so the watcher refuses.
func TestWatch_RefusesNonLeader(t *testing.T) {
	t.Parallel()
	cmd := exec.Command("sleep", "5")
	assert.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	stop, started := Watch(Options{Pgid: cmd.Process.Pid, Limit: 1})
	assert.False(t, started, "a child in the caller's group is not its own leader")
	stop()
}

// setsidChild starts a sleep in a group of its own and returns its pid.
func setsidChild(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("sleep", "5")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	assert.NoError(t, cmd.Start())
	pid := cmd.Process.Pid
	t.Cleanup(func() {
		_ = syscall.Kill(-pid, syscall.SIGKILL)
		_, _ = cmd.Process.Wait()
	})
	return pid
}
