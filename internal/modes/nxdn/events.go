package nxdn

import (
	"net/http"

	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// sseChannelName is the SSE channel handed out by Deps.SSE.Channel. Kept
// as a constant so tests and handlers reference the same literal.
const sseChannelName = "nxdn"

// LogFilenamePattern matches the UTC-dated NXDNGateway log files under
// LogsDir. Used by the log-tailing watcher (future phase); exposed as
// an exported constant so the watcher package can reuse it.
const LogFilenamePattern = "NXDNGateway-2006-01-02.log"

// channel returns the shared SSE channel for this mode, creating it on
// first reference. Nil-Hub safe so unit tests that exercise rendering
// without SSE wiring don't crash.
func (m *Manager) channel() *sse.Channel {
	if m.deps.SSE == nil {
		return nil
	}
	return m.deps.SSE.Channel(sseChannelName)
}

// eventsHandler serves GET /events/nxdn. Subscribes the caller to the
// shared channel and emits an initial `link.state` snapshot frame so
// the UI has something to render before the first live tail event.
func (m *Manager) eventsHandler(w http.ResponseWriter, r *http.Request) {
	ch := m.channel()
	if ch == nil {
		http.Error(w, "sse hub not wired", http.StatusServiceUnavailable)
		return
	}
	lastID := r.Header.Get("Last-Event-ID")
	_ = ch.Subscribe(r.Context(), w, lastID, func(cl *sse.Client) error {
		return cl.Send("link.state", map[string]any{
			"mode":   "nxdn",
			"linked": false,
		})
	})
}
