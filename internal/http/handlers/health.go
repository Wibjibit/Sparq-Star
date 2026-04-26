package handlers

import "net/http"

// Health handles GET /healthz. Keeps the response minimal — systemd and
// uptime monitors depend on the literal "ok" text body and 200 status.
func (h *Handlers) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
