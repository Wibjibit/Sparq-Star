package sysinfo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadKernel returns the trimmed first line of /proc/version from the real
// filesystem, e.g. "Linux version 6.1.0-rpi7-rpi-v8 (...)".
func ReadKernel() (string, error) {
	return readKernelAt("/")
}

func readKernelAt(root string) (string, error) {
	path := filepath.Join(root, "proc", "version")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("sysinfo: read %s: %w", path, err)
	}
	// /proc/version is a single line but we guard against a trailing newline
	// and accidental multi-line content by keeping only the first line.
	line := strings.TrimRight(string(data), "\r\n")
	if idx := strings.IndexByte(line, '\n'); idx >= 0 {
		line = line[:idx]
	}
	return strings.TrimSpace(line), nil
}
