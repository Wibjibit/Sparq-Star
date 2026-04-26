package sysinfo

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ReadUptime reads /proc/uptime from the real filesystem.
func ReadUptime() (time.Duration, error) {
	return readUptimeAt("/")
}

func readUptimeAt(root string) (time.Duration, error) {
	path := filepath.Join(root, "proc", "uptime")
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("sysinfo: read %s: %w", path, err)
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, fmt.Errorf("sysinfo: %s: empty", path)
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, fmt.Errorf("sysinfo: %s: parse seconds: %w", path, err)
	}
	return time.Duration(secs * float64(time.Second)), nil
}
