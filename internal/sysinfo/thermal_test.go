package sysinfo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadThermal_HappyPath(t *testing.T) {
	info, err := readThermalAt(hostAFixture)
	if err != nil {
		t.Fatalf("readThermalAt: %v", err)
	}
	if info.CPUMilliC != 45678 {
		t.Errorf("CPUMilliC = %d, want 45678", info.CPUMilliC)
	}
}

func TestReadThermal_MissingFileIsZero(t *testing.T) {
	info, err := readThermalAt("testdata/proc-fixtures/host-no-thermal")
	if err != nil {
		t.Fatalf("expected nil err on missing thermal zone, got %v", err)
	}
	if info.CPUMilliC != 0 {
		t.Errorf("CPUMilliC = %d on missing file, want 0", info.CPUMilliC)
	}
}

func TestReadThermal_BadContents(t *testing.T) {
	dir := t.TempDir()
	zone := filepath.Join(dir, "sys", "class", "thermal", "thermal_zone0")
	if err := os.MkdirAll(zone, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(zone, "temp"), []byte("not-a-number"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readThermalAt(dir); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestReadThermal_EmptyFileIsZero(t *testing.T) {
	dir := t.TempDir()
	zone := filepath.Join(dir, "sys", "class", "thermal", "thermal_zone0")
	if err := os.MkdirAll(zone, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(zone, "temp"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := readThermalAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.CPUMilliC != 0 {
		t.Errorf("CPUMilliC = %d, want 0", info.CPUMilliC)
	}
}
