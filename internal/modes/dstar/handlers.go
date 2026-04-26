package dstar

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
)

// reflectorFamily is one group of reflector hostlist files (the tabs on the
// reflector picker). The hostlist files are installed by
// helperclient.HostlistsRefresh under deps.HostlistsDir and are read
// through the /api/v1/hostlists/{name} endpoint by the browser.
type reflectorFamily struct {
	Slug    string
	Label   string
	Hostset string // canonical hostlist filename
}

var reflectorFamilies = []reflectorFamily{
	{Slug: "dcs", Label: "DCS", Hostset: "DCS_Hosts.txt"},
	{Slug: "dextra", Label: "DExtra", Hostset: "DExtra_Hosts.txt"},
	{Slug: "dplus", Label: "DPlus (REF)", Hostset: "DPlus_Hosts.txt"},
	{Slug: "xlx", Label: "XLX", Hostset: "XLXHosts.txt"},
	{Slug: "ccs", Label: "CCS", Hostset: "CCS_Hosts.txt"},
}

// dstarPage is the template payload for /modes/dstar.
type dstarPage struct {
	Title              string
	Subtitle           string
	NavKey             string
	CSRFToken          string
	Families           []reflectorFamily
	Links              []LinkState
	LinkDeferredReason string
}

// handler bundles the Manager, deps, and helpers the HTTP routes call.
type handler struct {
	deps    modes.Deps
	manager *Manager
}

func newHandler(deps modes.Deps, mgr *Manager) *handler {
	return &handler{deps: deps, manager: mgr}
}

// page renders the /modes/dstar HTML page.
func (h *handler) page(w http.ResponseWriter, _ *http.Request) {
	data := dstarPage{
		Title:     "D-STAR",
		Subtitle:  "Reflector picker and live link state",
		NavKey:    "modes",
		CSRFToken: h.deps.CSRFToken,
		Families:  reflectorFamilies,
		Links:     h.manager.Snapshot(),
		LinkDeferredReason: "D-Star link action is deferred to Phase 5.1 — " +
			"see Plans/handoffs/phase-5-handoff.md",
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.deps.Renderer.Render(w, "pages/modes_dstar.html", data); err != nil {
		if h.deps.Log != nil {
			h.deps.Log.Error("render dstar page", "err", err)
		}
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// enable handles POST /api/v1/modes/dstar/enable.
func (h *handler) enable(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.manager.Enable(ctx); err != nil {
		writeErr(w, http.StatusBadGateway, "helper_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": true})
}

// disable handles POST /api/v1/modes/dstar/disable.
func (h *handler) disable(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.manager.Disable(ctx); err != nil {
		writeErr(w, http.StatusBadGateway, "helper_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
}

// linkOrUnlink is the single handler used for POST /api/v1/modes/dstar/link
// and .../unlink. Both return 501 Not Implemented with a structured "deferred"
// error body for Phase 5. See manager.go ErrDeferred for the why.
func (h *handler) linkOrUnlink(w http.ResponseWriter, _ *http.Request) {
	// Intentionally does not call m.Link / m.Unlink to produce the 501;
	// the sentinel is checked to keep future wiring honest.
	var err error = ErrDeferred
	if !errors.Is(err, ErrDeferred) {
		writeErr(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"code":    "deferred",
			"message": "D-Star link/unlink deferred pending ircddbgateway remotecontrold framing",
		},
	})
}

// events handles GET /events/dstar. Emits a snapshot frame then streams
// live link-state transitions from the Publisher.
func (h *handler) events(w http.ResponseWriter, r *http.Request) {
	if h.deps.SSE == nil {
		http.Error(w, "sse disabled", http.StatusServiceUnavailable)
		return
	}
	ch := h.deps.SSE.Channel("dstar")
	lastEventID := r.Header.Get("Last-Event-ID")
	if err := ch.Subscribe(r.Context(), w, lastEventID, nil); err != nil && h.deps.Log != nil {
		h.deps.Log.Debug("events/dstar closed", "err", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"code": code, "message": msg},
	})
}
