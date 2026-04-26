package p25

import (
	"net/http"
)

// EventsP25 handles GET /events/p25. Subscribes the client to the shared
// "p25" SSE channel. The Phase 5 mode package does not own log-tailing of
// P25Gateway-*.log directly — a future daemons/p25gateway watcher will
// publish link/activity frames; Phase 5 wires the channel so the UI can
// subscribe today. When no publisher is active the client still receives
// heartbeat keepalives.
//
// Log path for the future tailer:
//
//	{LogsDir}/P25Gateway-YYYY-MM-DD.log   (UTC midnight rollover — see
//	  internal/daemons/common/rollover.go for CurrentAndLookback helpers)
func (h *handlers) EventsP25(w http.ResponseWriter, r *http.Request) {
	if h.deps.SSE == nil {
		http.Error(w, "sse disabled", http.StatusServiceUnavailable)
		return
	}
	ch := h.deps.SSE.Channel("p25")
	lastEventID := r.Header.Get("Last-Event-ID")
	if err := ch.Subscribe(r.Context(), w, lastEventID, nil); err != nil {
		if h.deps.Log != nil {
			h.deps.Log.Debug("events/p25 closed", "err", err)
		}
	}
}
