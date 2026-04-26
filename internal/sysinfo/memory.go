package sysinfo

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// MemoryInfo is the JSON-shaped memory summary. Kernel exposes /proc/meminfo
// in KB; we convert to MB (integer divide by 1024) so the API never leaks raw
// kernel units to the UI.
type MemoryInfo struct {
	TotalMB     uint64 `json:"total_mb"`
	AvailableMB uint64 `json:"available_mb"`
	SwapTotalMB uint64 `json:"swap_total_mb"`
	SwapFreeMB  uint64 `json:"swap_free_mb"`
}

// ReadMemory reads from the real /proc tree.
func ReadMemory() (MemoryInfo, error) {
	return readMemoryAt("/")
}

func readMemoryAt(root string) (MemoryInfo, error) {
	path := filepath.Join(root, "proc", "meminfo")
	return readMeminfo(path)
}

func readMeminfo(path string) (MemoryInfo, error) {
	var info MemoryInfo
	f, err := os.Open(path)
	if err != nil {
		return info, fmt.Errorf("sysinfo: open %s: %w", path, err)
	}
	defer f.Close()

	want := map[string]*uint64{
		"MemTotal":     &info.TotalMB,
		"MemAvailable": &info.AvailableMB,
		"SwapTotal":    &info.SwapTotalMB,
		"SwapFree":     &info.SwapFreeMB,
	}

	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	for s.Scan() {
		line := s.Text()
		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			continue
		}
		key := line[:colon]
		dst, ok := want[key]
		if !ok {
			continue
		}
		// Value is "   <number> kB" or occasionally unitless for HugePages
		// rows; we only consume keys that are documented in kB.
		fields := strings.Fields(line[colon+1:])
		if len(fields) == 0 {
			continue
		}
		kb, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return info, fmt.Errorf("sysinfo: %s: parse %s: %w", path, key, err)
		}
		*dst = kb / 1024
	}
	if err := s.Err(); err != nil {
		return info, fmt.Errorf("sysinfo: scan %s: %w", path, err)
	}
	return info, nil
}
