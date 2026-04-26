package sysinfo

import "testing"

func TestReadMemory_HappyPath(t *testing.T) {
	info, err := readMemoryAt(hostAFixture)
	if err != nil {
		t.Fatalf("readMemoryAt: %v", err)
	}
	// 4194304 kB / 1024 = 4096 MB
	if info.TotalMB != 4096 {
		t.Errorf("TotalMB = %d, want 4096", info.TotalMB)
	}
	if info.AvailableMB != 2048 {
		t.Errorf("AvailableMB = %d, want 2048", info.AvailableMB)
	}
	if info.SwapTotalMB != 512 {
		t.Errorf("SwapTotalMB = %d, want 512", info.SwapTotalMB)
	}
	if info.SwapFreeMB != 512 {
		t.Errorf("SwapFreeMB = %d, want 512", info.SwapFreeMB)
	}
}

func TestReadMemory_NoSwap(t *testing.T) {
	info, err := readMemoryAt("testdata/proc-fixtures/host-noswap")
	if err != nil {
		t.Fatalf("readMemoryAt noswap: %v", err)
	}
	if info.SwapTotalMB != 0 {
		t.Errorf("SwapTotalMB = %d, want 0", info.SwapTotalMB)
	}
	if info.SwapFreeMB != 0 {
		t.Errorf("SwapFreeMB = %d, want 0", info.SwapFreeMB)
	}
	if info.TotalMB != 2048 {
		t.Errorf("TotalMB = %d, want 2048", info.TotalMB)
	}
}

func TestReadMemory_MissingFile(t *testing.T) {
	if _, err := readMemoryAt("testdata/does-not-exist"); err == nil {
		t.Fatal("expected error")
	}
}
