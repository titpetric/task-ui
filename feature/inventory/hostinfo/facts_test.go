package hostinfo_test

import (
	"testing"

	"github.com/titpetric/task-ui/feature/inventory/hostinfo"
	"github.com/titpetric/task-ui/internal/assert"
)

// The host's answer splits into its filesystems and its containers.
func TestParseFacts(t *testing.T) {
	t.Parallel()
	facts := hostinfo.ParseFacts(df + "@@docker\n" + `{"Names":"db","State":"running"}` + "\n@@exit 0\n")
	assert.Len(t, facts.Filesystems, 4)
	assert.Len(t, facts.Containers, 1)
	assert.True(t, facts.Docker)

	var empty *hostinfo.Facts
	assert.Nil(t, empty)
	none := hostinfo.ParseFacts(df + "@@docker\n@@exit 127\n")
	assert.False(t, none.Docker)
	assert.Len(t, none.Containers, 0)
}

// The metrics snapshot parses cores, uptime, CPU, memory and disk over ssh.
func TestParseMetrics(t *testing.T) {
	t.Parallel()
	metrics := hostinfo.ParseMetrics("cpus: 8\nuptime: 172800\nmem_total: 33554432\nmem_available: 16777216\ncpu_sample: 1000 500\ncpu_sample: 1200 600\n")
	assert.True(t, metrics.OK)
	assert.Equal(t, 8, metrics.CPUs)
	assert.Equal(t, 48.0, metrics.Uptime.Hours())
	assert.Equal(t, 32.0, metrics.MemoryTotal)
	assert.Equal(t, 16.0, metrics.MemoryUsed)
	assert.Equal(t, 50.0, metrics.MemoryPercent)
	assert.Equal(t, 50.0, metrics.CPU)
}

// docker stats fills CPU, memory and share into the matching docker ps container.
func TestParseDockerStats(t *testing.T) {
	t.Parallel()
	out := `{"Name":"db","CPUPerc":"1.50%","MemUsage":"9.582MiB / 7.64GiB","MemPerc":"0.12%"}` + "\nnot json\n"
	stats := hostinfo.ParseDockerStats(out)
	assert.Len(t, stats, 1)
	assert.Equal(t, 1.5, stats["db"].CPU)
	assert.Equal(t, 0.12, stats["db"].MemoryShare)
	assert.True(t, stats["db"].Memory > 9 && stats["db"].Memory < 10)
	facts := hostinfo.ParseFacts("@@metrics\ncpus: 2\n@@df\n" + df + "@@docker\n" + `{"Names":"db","Image":"postgres","State":"running","Status":"Up","Size":"1MB (virtual 2MB)"}` + "\n@@exit 0\n@@stats\n" + out)
	assert.True(t, facts.Containers[0].Stats)
	assert.Equal(t, 1.5, facts.Containers[0].CPU)
}
