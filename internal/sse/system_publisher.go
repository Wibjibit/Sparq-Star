package sse

import (
	"context"
	"log/slog"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/sysinfo"
)

// SystemFastInterval is the cadence the system publisher uses for the
// continuously-changing telemetry fields (load, temp, net). Matches
// Plans/sse-channel-registry.md row 7 and Plans/api-contracts.md line 57.
const SystemFastInterval = 5 * time.Second

// SystemSlowInterval is the cadence for the slow-lane system.version
// event (kernel, hostname, daemon versions). Longer cadence keeps the
// helper RPC load low — versions only change on update.
const SystemSlowInterval = 30 * time.Second

// System channel + event names. Duplicated verbatim from
// internal/http/handlers/system.go so the publisher package does not
// import handlers (which would form an import cycle through
// render/helperclient/sse → sse).
const (
	systemChannelName  = "system"
	systemEventLoad    = "system.load"
	systemEventTemp    = "system.temp"
	systemEventNet     = "system.net"
	systemEventVersion = "system.version"
)

// SystemSnapshotReader is the slice of *sysinfo.Reader the publisher
// consumes. Agent A's Reader.Snapshot has a no-error signature; this
// interface mirrors that. Kept narrow so tests can swap in a fake
// without building a /proc fixture tree.
type SystemSnapshotReader interface {
	Snapshot(ctx context.Context) sysinfo.Snapshot
}

// SystemVersionFetcher is the slice of *helperclient.Client the
// publisher calls on the slow lane. Same rationale as
// SystemSnapshotReader: narrow interface for cheap testing.
type SystemVersionFetcher interface {
	SystemInfo(ctx context.Context) (*helperclient.SystemInfoResult, error)
}

// SystemPublisher owns the goroutine that ticks /events/system. One
// instance per sparq-web process; Run blocks until the context is
// cancelled. The publisher is idempotent: publishing before any client
// has connected is a no-op from the client's perspective, but the
// hub's replay ring is still populated so a late-connecting client
// sees the last-good snapshot via replay.
type SystemPublisher struct {
	Reader   SystemSnapshotReader
	Helper   SystemVersionFetcher
	Hub      *Hub
	Log      *slog.Logger
	FastTick time.Duration
	SlowTick time.Duration

	// ReadTimeout bounds a single Reader.Snapshot / Helper.SystemInfo
	// call. Exposed as a field so tests can shorten it; production
	// leaves it at zero, which falls back to defaultSystemReadTimeout.
	ReadTimeout time.Duration
}

// defaultSystemReadTimeout matches the handler-side ctx timeout. Kept
// short on purpose — the publisher should never block the tick by
// waiting on a wedged reader.
const defaultSystemReadTimeout = 3 * time.Second

// Run drives the publisher's two tickers until ctx is cancelled. A
// one-shot initial publish happens before the first tick so
// early-connecting subscribers don't wait 5 s for first paint.
func (p *SystemPublisher) Run(ctx context.Context) error {
	if p.Hub == nil {
		return nil
	}
	log := p.Log
	if log == nil {
		log = slog.Default()
	}

	fast := p.FastTick
	if fast <= 0 {
		fast = SystemFastInterval
	}
	slow := p.SlowTick
	if slow <= 0 {
		slow = SystemSlowInterval
	}

	// Prime the ring on startup so the first /events/system subscriber
	// gets data immediately via replay rather than waiting a full tick.
	p.publishFast(ctx)
	p.publishSlow(ctx, log)

	fastTicker := time.NewTicker(fast)
	defer fastTicker.Stop()
	slowTicker := time.NewTicker(slow)
	defer slowTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-fastTicker.C:
			p.publishFast(ctx)
		case <-slowTicker.C:
			p.publishSlow(ctx, log)
		}
	}
}

// publishFast reads a fresh sysinfo snapshot and emits the three
// high-cadence events (load, temp, net). With nil Reader this is a
// no-op — the handler still serves heartbeat comments.
func (p *SystemPublisher) publishFast(parent context.Context) {
	snap, ok := p.readSnapshot(parent)
	if !ok {
		return
	}
	ch := p.Hub.Channel(systemChannelName)
	ch.Publish(systemEventLoad, map[string]any{
		"cpu":            snap.CPU,
		"mem":            snap.Memory,
		"disk":           snap.Disk,
		"uptime_seconds": snap.UptimeSeconds,
	})
	ch.Publish(systemEventTemp, snap.Thermal)
	ch.Publish(systemEventNet, snap.Network)
}

// publishSlow reads a fresh snapshot (cheap) and asks the helper for
// versions (slower, may fail). Helper errors are logged at debug, not
// warn, because the helper-down case is also exercised by the one-shot
// REST endpoint and alerts already fire there.
func (p *SystemPublisher) publishSlow(parent context.Context, log *slog.Logger) {
	snap, ok := p.readSnapshot(parent)
	if !ok {
		return
	}
	versions := snap.Versions
	if p.Helper != nil {
		ctx, cancel := context.WithTimeout(parent, p.timeout())
		info, err := p.Helper.SystemInfo(ctx)
		cancel()
		switch {
		case err != nil:
			log.Debug("system publisher: helper versions unavailable", "err", err)
		case info != nil && info.Versions != nil:
			versions = info.Versions
		}
	}
	if versions == nil {
		versions = map[string]string{}
	}
	p.Hub.Channel(systemChannelName).Publish(systemEventVersion, map[string]any{
		"kernel":   snap.Kernel,
		"hostname": snap.Hostname,
		"versions": versions,
	})
}

// readSnapshot is the shared reader path, returning false when the
// caller should skip this tick (nil reader).
func (p *SystemPublisher) readSnapshot(parent context.Context) (sysinfo.Snapshot, bool) {
	if p.Reader == nil {
		return sysinfo.Snapshot{}, false
	}
	ctx, cancel := context.WithTimeout(parent, p.timeout())
	defer cancel()
	return p.Reader.Snapshot(ctx), true
}

func (p *SystemPublisher) timeout() time.Duration {
	if p.ReadTimeout > 0 {
		return p.ReadTimeout
	}
	return defaultSystemReadTimeout
}
