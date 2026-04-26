package sysinfo

import (
	"os"
	"path/filepath"
	"testing"
)

const hostAFixture = "testdata/proc-fixtures/host-A"

func TestReadCPU_HappyPath(t *testing.T) {
	info, err := readCPUAt(hostAFixture)
	if err != nil {
		t.Fatalf("readCPUAt: %v", err)
	}
	if info.Load != [3]float64{0.42, 0.51, 0.38} {
		t.Errorf("Load = %v, want [0.42 0.51 0.38]", info.Load)
	}
	if info.Count != 4 {
		t.Errorf("Count = %d, want 4", info.Count)
	}
}

func TestReadCPU_MissingFile(t *testing.T) {
	_, err := readCPUAt("testdata/does-not-exist")
	if err == nil {
		t.Fatal("expected error for missing /proc/loadavg")
	}
}

func TestReadCPU_BadLoadavg(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "proc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "proc", "loadavg"), []byte("not-a-number rest\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "proc", "cpuinfo"), []byte("processor : 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readCPUAt(dir); err == nil {
		t.Fatal("expected parse error for bad loadavg")
	}
}

func TestReadCPU_SingleCore(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "proc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "proc", "loadavg"), []byte("0.01 0.02 0.03 1/10 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "proc", "cpuinfo"), []byte("processor\t: 0\nBogoMIPS\t: 100\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := readCPUAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Count != 1 {
		t.Errorf("single-core count = %d, want 1", info.Count)
	}
}
