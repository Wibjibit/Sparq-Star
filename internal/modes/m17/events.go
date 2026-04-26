package m17

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/daemons/common"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// sseChannelName matches the route /events/m17. A named channel shares one
// replay ring across all live subscribers via the shared sse.Hub.
const sseChannelName = "m17"

// snapshot is the initial frame sent after handshake on /events/m17.
// Fields are intentionally loose: the UI reconciles free-text targets
// because M17 has no canonical reflector registry in the refresh bundle.
type snapshot struct {
	Enabled     bool      `json:"enabled"`
	Linked      bool      `json:"linked"`
	Target      string    `json:"target,omitempty"`
	PortKnown   bool      `json:"port_known"`
	LogToday    string    `json:"log_today,omitempty"`
	GeneratedAt time.Time `json:"generated_at"`
}

// events handles GET /events/m17. Subscribes the caller to the shared M17
// channel; the initial callback emits a best-effort snapshot so the UI can
// render before live frames flow.
func (m *manager) events(w http.ResponseWriter, r *http.Request) {
	if m.deps.SSE == nil {
		http.Error(w, "sse hub not wired", http.StatusServiceUnavailable)
		return
	}
	ch := m.deps.SSE.Channel(sseChannelName)
	last := r.Header.Get("Last-Event-ID")

	_ = ch.Subscribe(r.Context(), w, last, func(cl *sse.Client) error {
		return cl.Send("m17.snapshot", m.buildSnapshot())
	})
}

// buildSnapshot assembles the initial frame from readily-available signals.
// This is intentionally non-fatal on missing inputs — the UI degrades to
// "unknown" when fields are absent.
func (m *manager) buildSnapshot() snapshot {
	now := time.Now()
	out := snapshot{GeneratedAt: now}
	if _, err := m.resolvePort(); err == nil {
		out.PortKnown = true
	}
	if m.deps.LogsDir != "" {
		today, _, _ := common.CurrentAndLookback(now, logFilenamePattern, common.DefaultLookback)
		if today != "" {
			out.LogToday = filepath.Join(m.deps.LogsDir, today)
		}
	}
	return out
}
