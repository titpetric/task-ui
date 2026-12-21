package hostinfo

import (
	"strconv"
	"strings"
	"time"
)

// Metrics is the snapshot of a host read over ssh: its cores, uptime,
// CPU share, memory and root disk use.
type Metrics struct {
	CPUs          int
	Uptime        time.Duration
	CPU           float64
	MemoryTotal   float64
	MemoryUsed    float64
	MemoryPercent float64
	DiskTotal     float64
	DiskUsed      float64
	DiskPercent   float64
	OK            bool
}

// Facts are what a host told over ssh: its metrics, its durable filesystems,
// and its containers with their sizes and measures when docker answered.
type Facts struct {
	Metrics     Metrics
	Filesystems []Filesystem
	Containers  []DockerContainer
	Docker      bool
	At          time.Time
	Err         error
}

// script is what the host runs: a metrics snapshot, df in bytes, docker ps
// with sizes as JSON lines, and docker stats, each through sudo when needed.
const script = `echo '@@metrics'; ` +
	`echo "cpus: $(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN 2>/dev/null || grep -c '^processor' /proc/cpuinfo 2>/dev/null)"; ` +
	`echo "uptime: $(cut -d. -f1 /proc/uptime 2>/dev/null)"; ` +
	`awk '/^MemTotal:/{print "mem_total: " $2}' /proc/meminfo 2>/dev/null; ` +
	`awk '/^MemAvailable:/{print "mem_available: " $2}' /proc/meminfo 2>/dev/null; ` +
	`awk '/^MemFree:/{print "mem_free: " $2}' /proc/meminfo 2>/dev/null; ` +
	`awk '/^cpu /{t=0; for(i=2;i<=9;i++) t+=$i; print "cpu_sample: " t, $5+$6}' /proc/stat 2>/dev/null; ` +
	`sleep 0.2; ` +
	`awk '/^cpu /{t=0; for(i=2;i<=9;i++) t+=$i; print "cpu_sample: " t, $5+$6}' /proc/stat 2>/dev/null; ` +
	`echo '@@df'; df -PT -B1 2>/dev/null; echo '@@docker'; ` +
	`{ docker ps --size --format '{{json .}}' 2>/dev/null || sudo -n docker ps --size --format '{{json .}}' 2>/dev/null; }; echo "@@exit $?"; ` +
	`echo '@@stats'; ` +
	`{ docker stats --no-stream --format '{{json .}}' 2>/dev/null || sudo -n docker stats --no-stream --format '{{json .}}' 2>/dev/null; }`

// ParseFacts reads the output of script.
func ParseFacts(out string) *Facts {
	metricsText := ""
	rest := out
	if _, after, ok := strings.Cut(out, "@@metrics\n"); ok {
		metricsText, rest, _ = strings.Cut(after, "@@df\n")
	}
	if _, after, ok := strings.Cut(rest, "@@df\n"); ok {
		rest = after
	}
	df, rest, _ := strings.Cut(rest, "@@docker\n")
	ps, rest, _ := strings.Cut(rest, "@@exit ")
	exitLine, statsText, _ := strings.Cut(rest, "\n")
	statsText = strings.TrimPrefix(statsText, "@@stats\n")
	containers := ParseDockerPS(ps)
	applyDockerStats(containers, statsText)
	filesystems := Durable(ParseDF(df))
	metrics := ParseMetrics(metricsText)
	metrics.DiskTotal, metrics.DiskUsed = diskUsage(ParseDF(df), filesystems)
	if metrics.DiskTotal > 0 {
		metrics.DiskPercent = metrics.DiskUsed * 100 / metrics.DiskTotal
	}
	return &Facts{
		Metrics:     metrics,
		Filesystems: filesystems,
		Containers:  containers,
		Docker:      strings.TrimSpace(exitLine) == "0",
	}
}

// ParseMetrics reads the key: value lines of the metrics snapshot.
func ParseMetrics(out string) Metrics {
	var m Metrics
	var totalKB, availableKB, freeKB float64
	var total, idle float64
	var samples int
	for _, line := range strings.Split(out, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "cpus":
			m.CPUs, _ = strconv.Atoi(value)
		case "uptime":
			seconds, _ := strconv.ParseFloat(value, 64)
			m.Uptime = time.Duration(seconds) * time.Second
		case "mem_total":
			totalKB = kib(value)
		case "mem_available":
			availableKB = kib(value)
		case "mem_free":
			freeKB = kib(value)
		case "cpu_sample":
			fields := strings.Fields(value)
			if len(fields) < 2 {
				continue
			}
			t, _ := strconv.ParseFloat(fields[0], 64)
			i, _ := strconv.ParseFloat(fields[1], 64)
			if samples == 0 {
				total, idle = t, i
			} else if dt := t - total; dt > 0 {
				m.CPU = (dt - (i - idle)) * 100 / dt
			}
			samples++
		}
	}
	if totalKB > 0 {
		if availableKB == 0 {
			availableKB = freeKB
		}
		m.MemoryTotal = totalKB / (1024 * 1024)
		m.MemoryUsed = (totalKB - availableKB) / (1024 * 1024)
		m.MemoryPercent = (totalKB - availableKB) * 100 / totalKB
	}
	m.OK = m.CPUs > 0 || m.MemoryTotal > 0
	return m
}

// kib reads a /proc/meminfo value in KiB.
func kib(value string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return v
}

// diskUsage is the durable filesystems' size and use in GiB, or the root's
// when none is durable.
func diskUsage(all, durable []Filesystem) (total, used float64) {
	for _, fs := range durable {
		total += float64(fs.Size) / gib
		used += float64(fs.Used) / gib
	}
	if total > 0 {
		return total, used
	}
	for _, fs := range all {
		if fs.Mount == "/" {
			return float64(fs.Size) / gib, float64(fs.Used) / gib
		}
	}
	return 0, 0
}

// applyDockerStats fills each container's CPU, memory and share from docker stats.
func applyDockerStats(containers []DockerContainer, out string) {
	stats := ParseDockerStats(out)
	for i := range containers {
		if st, ok := stats[containers[i].Name]; ok {
			containers[i].Stats = true
			containers[i].CPU = st.CPU
			containers[i].Memory = st.Memory
			containers[i].MemoryShare = st.MemoryShare
		}
	}
}
