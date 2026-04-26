package sysinfo

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// CPUInfo is the JSON-shaped view of current load average and logical core count.
// Load is always length 3 (1/5/15 minute averages from /proc/loadavg).
type CPUInfo struct {
	Load  [3]float64 `json:"load"`
	Count int        `json:"count"`
}

// ReadCPU reads from the real /proc tree.
func ReadCPU() (CPUInfo, error) {
	return readCPUAt("/")
}

// readCPUAt composes /proc paths under root so tests can substitute a fixture.
func readCPUAt(root string) (CPUInfo, error) {
	var info CPUInfo

	load, err := readLoadAvg(filepath.Join(root, "proc", "loadavg"))
	if err != nil {
		return info, err
	}
	info.Load = load

	count, err := readCoreCount(filepath.Join(root, "proc", "cpuinfo"))
	if err != nil {
		return info, err
	}
	info.Count = count

	return info, nil
}

func readLoadAvg(path string) ([3]float64, error) {
	var load [3]float64
	data, err := os.ReadFile(path)
	if err != nil {
		return load, fmt.Errorf("sysinfo: read %s: %w", path, err)
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return load, fmt.Errorf("sysinfo: %s: expected 3+ fields, got %d", path, len(fields))
	}
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return load, fmt.Errorf("sysinfo: %s: parse load[%d]: %w", path, i, err)
		}
		load[i] = v
	}
	return load, nil
}

// readCoreCount counts "processor" keys in /proc/cpuinfo. On SMP kernels each
// logical CPU gets its own "processor : N" block, which is the figure the UI
// wants (matches what `nproc` shows on a Pi 4/5).
func readCoreCount(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("sysinfo: open %s: %w", path, err)
	}
	defer f.Close()

	count := 0
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	for s.Scan() {
		line := s.Text()
		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			continue
		}
		key := strings.TrimSpace(line[:colon])
		if key == "processor" {
			count++
		}
	}
	if err := s.Err(); err != nil {
		return 0, fmt.Errorf("sysinfo: scan %s: %w", path, err)
	}
	return count, nil
}
