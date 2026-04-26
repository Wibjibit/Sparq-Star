package sysinfo

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// InterfaceStat is a single interface row in the JSON payload.
type InterfaceStat struct {
	Name    string `json:"name"`
	RxBytes uint64 `json:"rx_bytes"`
	TxBytes uint64 `json:"tx_bytes"`
}

// ReadNetwork enumerates /sys/class/net on the real filesystem.
func ReadNetwork() ([]InterfaceStat, error) {
	return readNetworkAt("/")
}

// readNetworkAt lists interfaces under root/sys/class/net, skipping loopback
// and docker bridges, and reports rx/tx byte counters. A missing directory
// degrades to an empty slice with nil error so dev hosts without the Linux
// /sys layout don't poison the aggregate snapshot.
func readNetworkAt(root string) ([]InterfaceStat, error) {
	base := filepath.Join(root, "sys", "class", "net")
	entries, err := os.ReadDir(base)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("sysinfo: readdir %s: %w", base, err)
	}

	out := make([]InterfaceStat, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if skipInterface(name) {
			continue
		}
		rx, err := readStatisticCounter(filepath.Join(base, name, "statistics", "rx_bytes"))
		if err != nil {
			return nil, err
		}
		tx, err := readStatisticCounter(filepath.Join(base, name, "statistics", "tx_bytes"))
		if err != nil {
			return nil, err
		}
		out = append(out, InterfaceStat{Name: name, RxBytes: rx, TxBytes: tx})
	}

	// Deterministic order keeps SSE frames stable across polls — the kernel
	// happens to return interfaces in creation order, but we don't rely on it.
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// skipInterface filters pseudo devices the dashboard never cares about.
// Loopback is always "lo"; docker bridges are always "docker<digits>".
func skipInterface(name string) bool {
	if name == "lo" {
		return true
	}
	if strings.HasPrefix(name, "docker") {
		return true
	}
	return false
}

func readStatisticCounter(path string) (uint64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// A missing counter file for an up interface is a /sys inconsistency
		// rather than a dev-host degradation, so surface it. The skip-list
		// already handled the "interface shouldn't be there" case.
		return 0, fmt.Errorf("sysinfo: read %s: %w", path, err)
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		return 0, nil
	}
	n, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("sysinfo: %s: parse counter: %w", path, err)
	}
	return n, nil
}
