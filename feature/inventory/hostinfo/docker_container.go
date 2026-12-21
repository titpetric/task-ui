package hostinfo

import (
	"encoding/json"
	"strconv"
	"strings"
)

// DockerContainer is a container as docker ps --size lists it: its name,
// image, state and status, the size of its writable layer and of the
// whole, the image under it included, in bytes, and its CPU and memory
// when docker stats answered.
type DockerContainer struct {
	Name        string  `json:"name"`
	Image       string  `json:"image"`
	State       string  `json:"state"`
	Status      string  `json:"status"`
	SizeRw      uint64  `json:"size_rw"`
	SizeVirtual uint64  `json:"size_virtual"`
	CPU         float64 `json:"cpu"`
	Memory      float64 `json:"memory"`
	MemoryShare float64 `json:"memory_share"`
	Stats       bool    `json:"stats"`
}

// psLine is a line of docker ps --format '{{json .}}'.
type psLine struct {
	Names  string `json:"Names"`
	Image  string `json:"Image"`
	State  string `json:"State"`
	Status string `json:"Status"`
	Size   string `json:"Size"`
}

// ParseDockerPS reads docker ps --size --format '{{json .}}' output, a container a line, skipping lines of no JSON.
func ParseDockerPS(out string) []DockerContainer {
	var containers []DockerContainer
	for _, line := range strings.Split(out, "\n") {
		var ps psLine
		if json.Unmarshal([]byte(strings.TrimSpace(line)), &ps) != nil || ps.Names == "" {
			continue
		}
		name, _, _ := strings.Cut(ps.Names, ",")
		rw, virtual := parseSize(ps.Size)
		containers = append(containers, DockerContainer{Name: name, Image: ps.Image, State: ps.State, Status: ps.Status, SizeRw: rw, SizeVirtual: virtual})
	}
	return containers
}

// parseSize reads docker's size column, "12.3kB (virtual 150MB)": the
// writable layer and the whole.
func parseSize(size string) (rw, virtual uint64) {
	first, rest, _ := strings.Cut(size, " (virtual ")
	return humanBytes(first), humanBytes(strings.TrimSuffix(rest, ")"))
}

// DockerStat is one container's measures from docker stats.
type DockerStat struct {
	CPU         float64
	Memory      float64
	MemoryShare float64
}

// statsLine is a line of docker stats --no-stream --format '{{json .}}'.
type statsLine struct {
	Name     string `json:"Name"`
	CPUPerc  string `json:"CPUPerc"`
	MemUsage string `json:"MemUsage"`
	MemPerc  string `json:"MemPerc"`
}

// ParseDockerStats reads docker stats --no-stream --format '{{json .}}' output, keyed by container name.
func ParseDockerStats(out string) map[string]DockerStat {
	stats := map[string]DockerStat{}
	for _, line := range strings.Split(out, "\n") {
		var row statsLine
		if json.Unmarshal([]byte(strings.TrimSpace(line)), &row) != nil || row.Name == "" {
			continue
		}
		used, _, _ := strings.Cut(row.MemUsage, "/")
		stats[row.Name] = DockerStat{
			CPU:         percent(row.CPUPerc),
			Memory:      float64(parseStatsBytes(used)) / (1024 * 1024),
			MemoryShare: percent(row.MemPerc),
		}
	}
	return stats
}

// percent reads a docker percentage, "1.23%".
func percent(text string) float64 {
	value, _ := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(text), "%"), 64)
	return value
}

// parseStatsBytes reads docker stats' binary units, "9.582MiB".
func parseStatsBytes(s string) uint64 {
	s = strings.TrimSpace(s)
	for _, unit := range []struct {
		suffix string
		scale  float64
	}{{"TiB", 1 << 40}, {"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10}, {"B", 1}} {
		if number, ok := strings.CutSuffix(s, unit.suffix); ok {
			value, err := strconv.ParseFloat(strings.TrimSpace(number), 64)
			if err != nil {
				return 0
			}
			return uint64(value * unit.scale)
		}
	}
	return humanBytes(s)
}

// units are docker's size suffixes, decimal, largest first.
var units = []struct {
	suffix string
	scale  float64
}{{"TB", 1e12}, {"GB", 1e9}, {"MB", 1e6}, {"kB", 1e3}, {"B", 1}}

// humanBytes reads a size as docker prints one, "1.5GB", in bytes; 0
// for what it can't read.
func humanBytes(s string) uint64 {
	s = strings.TrimSpace(s)
	for _, unit := range units {
		if number, ok := strings.CutSuffix(s, unit.suffix); ok {
			value, err := strconv.ParseFloat(strings.TrimSpace(number), 64)
			if err != nil {
				return 0
			}
			return uint64(value * unit.scale)
		}
	}
	return 0
}
