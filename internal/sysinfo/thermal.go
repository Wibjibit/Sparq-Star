package sysinfo

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ThermalInfo is the JSON-shaped thermal summary. On a Pi the primary CPU
// zone is thermal_zone0 and the file reports milliCelsius as a plain int.
// We intentionally leak that unit to the API; the display layer converts.
type ThermalInfo struct {
	CPUMilliC int `json:"cpu_millic"`
}

// ReadThermal reads from the real /sys tree.
func ReadThermal() (ThermalInfo, error) {
	return readThermalAt("/")
}

// readThermalAt returns zero-value + nil error when the thermal zone file is
// absent (common on dev hosts without a matching /sys layout). Any other
// unexpected error is surfaced so real corruption does not silently read as
// "cold CPU".
func readThermalAt(root string) (ThermalInfo, error) {
	var info ThermalInfo
	path := filepath.Join(root, "sys", "class", "thermal", "thermal_zone0", "temp")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return info, nil
		}
		return info, fmt.Errorf("sysinfo: read %s: %w", path, err)
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		return info, nil
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		return info, fmt.Errorf("sysinfo: %s: parse milliC: %w", path, err)
	}
	info.CPUMilliC = n
	return info, nil
}
