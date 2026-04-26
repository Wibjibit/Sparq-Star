package sysinfo

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestSnapshot_HostA_PopulatesAllFields(t *testing.T) {
	r := ReaderAt(hostAFixture)
	snap := r.Snapshot(context.Background())

	if snap.CPU.Count != 4 {
		t.Errorf("CPU.Count = %d, want 4", snap.CPU.Count)
	}
	if snap.CPU.Load[0] == 0 {
		t.Error("CPU.Load[0] = 0 (reader failed silently)")
	}
	if snap.Memory.TotalMB != 4096 {
		t.Errorf("Memory.TotalMB = %d", snap.Memory.TotalMB)
	}
	if snap.Thermal.CPUMilliC != 45678 {
		t.Errorf("Thermal.CPUMilliC = %d", snap.Thermal.CPUMilliC)
	}
	if len(snap.Network) != 2 {
		t.Errorf("Network len = %d, want 2 (eth0+wlan0)", len(snap.Network))
	}
	if snap.UptimeSeconds != 864000 {
		t.Errorf("UptimeSeconds = %d, want 864000", snap.UptimeSeconds)
	}
	if !strings.HasPrefix(snap.Kernel, "Linux version") {
		t.Errorf("Kernel = %q", snap.Kernel)
	}
	if snap.Hostname == "" {
		t.Error("Hostname empty")
	}
	// Versions stays unset until Agent B wires the helper probe.
	if snap.Versions != nil {
		t.Errorf("Versions should be nil at the reader layer, got %v", snap.Versions)
	}
}

func TestSnapshot_JSONContractShape(t *testing.T) {
	r := ReaderAt(hostAFixture)
	snap := r.Snapshot(context.Background())

	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	for _, key := range []string{"cpu", "mem", "disk", "temp", "net", "uptime_seconds", "kernel", "hostname"} {
		if _, ok := obj[key]; !ok {
			t.Errorf("missing JSON key %q in snapshot: %s", key, raw)
		}
	}

	// Versions should be omitted when nil (omitempty).
	if _, ok := obj["versions"]; ok {
		t.Errorf("versions should be omitempty when unset, got: %s", raw)
	}

	// Round-trip back into a Snapshot and confirm a representative field.
	var round Snapshot
	if err := json.Unmarshal(raw, &round); err != nil {
		t.Fatalf("round-trip unmarshal: %v", err)
	}
	if round.CPU.Count != snap.CPU.Count {
		t.Errorf("round-trip CPU.Count = %d, want %d", round.CPU.Count, snap.CPU.Count)
	}
	if round.Memory.TotalMB != snap.Memory.TotalMB {
		t.Errorf("round-trip Memory.TotalMB = %d, want %d", round.Memory.TotalMB, snap.Memory.TotalMB)
	}
}

func TestSnapshot_DegradesOnMissingRoot(t *testing.T) {
	// When the root doesn't exist, every reader returns an error and the
	// Snapshot should still be a valid zero-but-non-panicking struct.
	r := ReaderAt("testdata/does-not-exist")
	snap := r.Snapshot(context.Background())
	// Hostname still comes from os.Hostname(), so may be set — we only
	// assert the no-panic / no-data contract for reader-dependent fields.
	if snap.CPU.Count != 0 {
		t.Errorf("CPU.Count should be zero on missing root, got %d", snap.CPU.Count)
	}
	if snap.Memory.TotalMB != 0 {
		t.Errorf("Memory.TotalMB should be zero on missing root, got %d", snap.Memory.TotalMB)
	}
	if snap.UptimeSeconds != 0 {
		t.Errorf("UptimeSeconds should be zero on missing root, got %d", snap.UptimeSeconds)
	}
}

func TestNewReader_DefaultsToRealRoot(t *testing.T) {
	r := NewReader()
	if r.root != "/" {
		t.Errorf("NewReader root = %q, want /", r.root)
	}
	// Calling Snapshot on the real filesystem must not panic, even on
	// Windows where almost every reader errors out.
	_ = r.Snapshot(context.Background())
}

func TestSnapshot_NilReceiver(t *testing.T) {
	var r *Reader
	// A nil *Reader is treated as "use real root" — defensive so a caller
	// that forgot to NewReader() doesn't nil-panic inside the SSE loop.
	snap := r.Snapshot(context.Background())
	_ = snap
}
