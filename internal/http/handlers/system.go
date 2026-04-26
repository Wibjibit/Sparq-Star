package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/sse"
	"github.com/Wibjibit/Sparq-Star/internal/sysinfo"
)

// systemCtxTimeout bounds any request-scoped call out to the sysinfo
// reader or the helper. Both are expected to complete in tens of
// milliseconds; the timeout is a belt-and-braces guard, not a tuning
// knob — a handler that hits this limit is already degraded.
const systemCtxTimeout = 3 * time.Second

// SystemChannelName is the SSE channel clients subscribe to for host
// telemetry. Matches Plans/sse-channel-registry.md row 7 (`/events/system`).
const SystemChannelName = "system"

// System-channel event names. Kept as constants so the publisher, the
// handler, and the tests all reference the same strings.
const (
	SystemEventLoad    = "system.load"
	SystemEventTemp    = "system.temp"
	SystemEventNet     = "system.net"
	SystemEventVersion = "system.version"
)

// APISystemInfo handles GET /api/v1/system/info. It returns a single
// JSON snapshot combining Agent A's sysinfo.Reader output with the
// slow-lane versions map Agent C's helper SystemInfo RPC exposes. If
// the helper is unreachable the snapshot is still returned — with an
// empty versions map and a warning logged — so the browser can paint.
func (h *Handlers) APISystemInfo(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), systemCtxTimeout)
	defer cancel()

	snap := h.readSnapshot(ctx)
	snap.Versions = h.fetchVersions(ctx)
	if snap.Versions == nil {
		snap.Versions = map[string]string{}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(snap); err != nil {
		h.Log.Debug("api/v1/system/info encode failed", "err", err)
	}
}

// EventsSystem handles GET /events/system. It subscribes the client to
// the shared "system" SSE channel, sends an initial one-shot snapshot
// so the UI paints before the next publisher tick, then blocks on the
// live stream until the client disconnects.
func (h *Handlers) EventsSystem(w http.ResponseWriter, r *http.Request) {
	if h.SSE == nil {
		http.Error(w, "sse disabled", http.StatusServiceUnavailable)
		return
	}
	ch := h.SSE.Channel(SystemChannelName)
	lastEventID := r.Header.Get("Last-Event-ID")

	initial := func(cl *sse.Client) error {
		ctx, cancel := context.WithTimeout(r.Context(), systemCtxTimeout)
		defer cancel()
		snap := h.readSnapshot(ctx)
		snap.Versions = h.fetchVersions(ctx)
		for _, ev := range splitSnapshot(snap) {
			if err := cl.Send(ev.name, ev.data); err != nil {
				return err
			}
		}
		return nil
	}

	if err := ch.Subscribe(r.Context(), w, lastEventID, initial); err != nil {
		if h.Log != nil {
			h.Log.Debug("events/system closed", "err", err)
		}
	}
}

// readSnapshot centralises the "sysinfo may be nil in tests" guard so
// the two handlers share one code path. Agent A's Reader.Snapshot does
// not return an error — missing fields degrade to zero values — so
// there's nothing to surface to the caller here either.
func (h *Handlers) readSnapshot(ctx context.Context) sysinfo.Snapshot {
	if h.Sysinfo == nil {
		return sysinfo.Snapshot{}
	}
	return h.Sysinfo.Snapshot(ctx)
}

// fetchVersions calls the helper's SystemInfo RPC and returns the
// Versions map. Any error is logged and converted to an empty map — the
// helper being down must not 500 the sysinfo endpoint. Callers have
// already populated the rest of the snapshot from /proc.
func (h *Handlers) fetchVersions(ctx context.Context) map[string]string {
	if h.HelperSystem == nil {
		return map[string]string{}
	}
	info, err := h.HelperSystem.SystemInfo(ctx)
	if err != nil {
		if h.Log != nil {
			h.Log.Warn("helper SystemInfo unavailable, returning empty versions", "err", err)
		}
		return map[string]string{}
	}
	if info == nil || info.Versions == nil {
		return map[string]string{}
	}
	return info.Versions
}

// systemEvent pairs an SSE event name with the already-composed payload
// so splitSnapshot can return an ordered slice — the handler emits
// load → temp → net → version so the UI paints the big three cards
// first and hostname/versions last.
type systemEvent struct {
	name string
	data any
}

// splitSnapshot turns a single sysinfo.Snapshot into the four event-type
// payloads /events/system publishes. Shared by the handler's
// initial-frame path and the SSE publisher so both emit identical
// shapes.
func splitSnapshot(snap sysinfo.Snapshot) []systemEvent {
	return []systemEvent{
		{name: SystemEventLoad, data: map[string]any{
			"cpu":            snap.CPU,
			"mem":            snap.Memory,
			"disk":           snap.Disk,
			"uptime_seconds": snap.UptimeSeconds,
		}},
		{name: SystemEventTemp, data: snap.Thermal},
		{name: SystemEventNet, data: snap.Network},
		{name: SystemEventVersion, data: systemVersionPayload(snap)},
	}
}

// systemVersionPayload returns the slow-lane shape. Hostname and kernel
// live here (not on system.load) because they only change on reboot or
// a kernel update, so publishing them every 5 s would be wasted bandwidth.
func systemVersionPayload(snap sysinfo.Snapshot) map[string]any {
	versions := snap.Versions
	if versions == nil {
		versions = map[string]string{}
	}
	return map[string]any{
		"kernel":   snap.Kernel,
		"hostname": snap.Hostname,
		"versions": versions,
	}
}
