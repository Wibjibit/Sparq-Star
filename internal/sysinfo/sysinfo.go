// Package sysinfo exposes pure-Go readers for the host-level data the
// Sparq dashboard renders on its system panel and streams over
// `/events/system`.
//
// All readers are:
//   - Pure Go. No CGO, no shell exec, no child processes.
//   - Rooted in /proc and /sys (plus syscall.Statfs for disk usage).
//   - Resilient to a dev-host filesystem layout: thermal zones, /sys/class/net,
//     and /proc/self/mountinfo are all missing-friendly, degrading the affected
//     field to its zero value rather than failing the snapshot.
//
// The root filesystem is injected through unexported readFooAt helpers so
// tests can point at testdata/proc-fixtures/ without touching the real /proc.
package sysinfo

import (
	"context"
	"os"
	"time"
)

// Snapshot is the JSON payload served by /api/v1/system/info and streamed on
// /events/system (system.load / system.temp / system.net / system.version).
//
// Versions is populated by the helper (Agent B) from daemon version probes;
// the readers in this package leave it empty.
type Snapshot struct {
	CPU           CPUInfo           `json:"cpu"`
	Memory        MemoryInfo        `json:"mem"`
	Disk          []Mount           `json:"disk"`
	Thermal       ThermalInfo       `json:"temp"`
	Network       []InterfaceStat   `json:"net"`
	UptimeSeconds int64             `json:"uptime_seconds"`
	Kernel        string            `json:"kernel"`
	Hostname      string            `json:"hostname"`
	Versions      map[string]string `json:"versions,omitempty"`
}

// Reader aggregates all host readings. A zero Reader targets the real "/"
// filesystem; ReaderAt lets tests redirect to a fixture root.
type Reader struct {
	root string
}

// NewReader returns a Reader bound to the real root filesystem.
func NewReader() *Reader {
	return &Reader{root: "/"}
}

// ReaderAt returns a Reader that sources /proc and /sys under the given root.
// Only intended for tests; production code calls NewReader().
func ReaderAt(root string) *Reader {
	return &Reader{root: root}
}

// Snapshot composes every reader. Each failing reader yields a zero value and
// the rest of the snapshot still populates, because the SSE slow lane would
// rather emit partial data than gap the whole frame on a transient read error.
//
// The context is accepted for API-surface compatibility with callers that
// treat snapshot gathering as cancellable; all underlying readers are
// synchronous file reads that complete well within a tick, so cancellation
// only matters if a future reader gains network I/O.
func (r *Reader) Snapshot(ctx context.Context) Snapshot {
	if r == nil || r.root == "" {
		r = NewReader()
	}
	_ = ctx

	var snap Snapshot

	if v, err := readCPUAt(r.root); err == nil {
		snap.CPU = v
	}
	if v, err := readMemoryAt(r.root); err == nil {
		snap.Memory = v
	}
	if v, err := readDiskAt(r.root); err == nil {
		snap.Disk = v
	}
	if v, err := readThermalAt(r.root); err == nil {
		snap.Thermal = v
	}
	if v, err := readNetworkAt(r.root); err == nil {
		snap.Network = v
	}
	if d, err := readUptimeAt(r.root); err == nil {
		snap.UptimeSeconds = int64(d / time.Second)
	}
	if v, err := readKernelAt(r.root); err == nil {
		snap.Kernel = v
	}
	// Hostname is an OS-level syscall, not /proc-rooted, so it's independent
	// of the fixture root. Tests that need a specific hostname set HOSTNAME
	// via os.Setenv before calling — but for the generic case we just read
	// whatever the kernel returns.
	if h, err := os.Hostname(); err == nil {
		snap.Hostname = h
	}

	return snap
}
