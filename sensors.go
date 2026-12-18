package main

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Pointers keep unavailable readings distinct from legitimate zeroes.
type sample struct {
	At       int64     `json:"at"`
	Temp     *float64  `json:"temp"`
	Usage    *float64  `json:"usage"`
	Averages []float64 `json:"averages"`
	Cores    int       `json:"cores"`
}

type monitor struct {
	mu       sync.Mutex
	history  []sample
	previous *counters
}

var sensors monitor

func readText(dir, file string) string {
	b, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readNumber(dir, file string, scale float64) *float64 {
	n, err := strconv.ParseInt(readText(dir, file), 10, 64)
	if err != nil {
		return nil
	}
	value := float64(n) / scale
	return &value
}

func cpuTemp(root string) *float64 {
	for _, pattern := range []string{"thermal/thermal_zone*", "hwmon/hwmon*"} {
		dirs, _ := filepath.Glob(filepath.Join(root, pattern))
		for _, dir := range dirs {
			var temp *float64
			if strings.HasPrefix(pattern, "thermal/") {
				if readText(dir, "type") != "cpu-thermal" {
					continue
				}
				temp = readNumber(dir, "temp", 1000)
			} else {
				if readText(dir, "name") != "cpu_thermal" {
					continue
				}
				temp = readNumber(dir, "temp1_input", 1000)
			}
			if temp != nil && *temp >= -50 && *temp <= 150 {
				return temp
			}
		}
	}
	return nil
}

func loadAverages(line string) []float64 {
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return nil
	}
	result := make([]float64, 3)
	for i := range result {
		n, err := strconv.ParseFloat(fields[i], 64)
		if err != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil
		}
		result[i] = n
	}
	return result
}

type counters struct{ busy, idle uint64 }

// /proc/stat's first eight CPU counters exclude the duplicate guest fields.
func parseCPU(line string) *counters {
	f := strings.Fields(line)
	if len(f) < 9 || f[0] != "cpu" {
		return nil
	}
	var c counters
	for i, field := range f[1:9] {
		n, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return nil
		}
		if i == 3 || i == 4 {
			c.idle += n
		} else {
			c.busy += n
		}
	}
	return &c
}

func (s *sample) load(prev, cur *counters) {
	if prev == nil || cur == nil || prev.busy > cur.busy || prev.idle > cur.idle {
		return
	}
	busy, idle := cur.busy-prev.busy, cur.idle-prev.idle
	if busy+idle == 0 {
		return
	}
	load := float64(busy) / float64(busy+idle)
	s.Usage = &load
}

const sampleInterval = 5 * time.Second
const historySize = 60

func (m *monitor) collect() {
	raw := readText("/proc", "stat")
	s := sample{At: time.Now().UnixMilli(), Temp: cpuTemp("/sys/class"), Averages: loadAverages(readText("/proc", "loadavg")), Cores: strings.Count(raw, "\ncpu")}
	line, _, _ := strings.Cut(raw, "\n")
	cur := parseCPU(line)
	m.mu.Lock()
	defer m.mu.Unlock()
	s.load(m.previous, cur)
	m.previous = cur
	if len(m.history) >= historySize {
		m.history = m.history[1:]
	}
	m.history = append(m.history, s)
}
func (m *monitor) start() {

	m.collect()
	go func() {
		ticker := time.NewTicker(sampleInterval)
		defer ticker.Stop()
		for range ticker.C {
			m.collect()
		}
	}()
}
func (m *monitor) snapshot() []sample {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]sample(nil), m.history...)
}
