package ysf

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// handlers groups the HTTP handlers mounted by Register. All fields are
// supplied by Register; never constructed directly.
type handlers struct {
	deps modes.Deps
	log  *slog.Logger
	mgr  *manager
}

// pageData is what the modes_ysf.html template receives. Mirrors the shape
// of handlers.pageData so the shared layout partials render cleanly.
type ysfPageData struct {
	Title     string
	Subtitle  string
	NavKey    string
	Nav       []ysfNavItem
	CSRFToken string
}

type ysfNavItem struct {
	Key   string
	Label string
	Icon  string
	Href  string
}

// defaultNav duplicates internal/http/handlers.defaultNav so the sidebar
// partial renders without a cross-package import. The two must stay in
// sync; kept intentionally short so drift is obvious in review.
var defaultNav = []ysfNavItem{
	{Key: "dashboard", Label: "Dashboard", Icon: "dashboard", Href: "/"},
	{Key: "modes", Label: "Modes", Icon: "modes", Href: "/modes"},
	{Key: "config", Label: "Configuration", Icon: "configuration", Href: "/config"},
	{Key: "logs", Label: "Logs", Icon: "logs", Href: "/logs"},
	{Key: "system", Label: "System", Icon: "system", Href: "/system"},
	{Key: "admin", Label: "Admin", Icon: "admin", Href: "/admin"},
}

// page handles GET /modes/ysf. Renders the full YSF page template.
func (h *handlers) page(w http.ResponseWriter, _ *http.Request) {
	data := ysfPageData{
		Title:     "System Fusion",
		NavKey:    "modes",
		Nav:       defaultNav,
		CSRFToken: h.deps.CSRFToken,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.deps.Renderer.Render(w, "pages/modes_ysf.html", data); err != nil {
		h.log.Error("render modes/ysf failed", "err", err)
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// apiEnable handles POST /api/v1/modes/ysf/enable.
func (h *handlers) apiEnable(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.mgr.enable(ctx); err != nil {
		writeErr(w, http.StatusBadGateway, "helper_failed", err.Error())
		return
	}
	writeOK(w)
}

// apiDisable handles POST /api/v1/modes/ysf/disable.
func (h *handlers) apiDisable(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.mgr.disable(ctx); err != nil {
		writeErr(w, http.StatusBadGateway, "helper_failed", err.Error())
		return
	}
	writeOK(w)
}

// apiLink handles POST /api/v1/modes/ysf/link. Body may be JSON or form.
// Required fields: type ("ysf"|"fcs"), id (5-digit string).
func (h *handlers) apiLink(w http.ResponseWriter, r *http.Request) {
	args, err := parseLinkArgs(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	switch strings.ToLower(args.Type) {
	case "ysf":
		if err := h.mgr.linkYSF(ctx, args.ID); err != nil {
			if errors.Is(err, ErrInvalidReflector) {
				writeErr(w, http.StatusBadRequest, "invalid_reflector", err.Error())
				return
			}
			writeErr(w, http.StatusBadGateway, "helper_failed", err.Error())
			return
		}
	case "fcs":
		if err := h.mgr.linkFCS(ctx, args.ID); err != nil {
			if errors.Is(err, ErrInvalidReflector) {
				writeErr(w, http.StatusBadRequest, "invalid_reflector", err.Error())
				return
			}
			writeErr(w, http.StatusBadGateway, "helper_failed", err.Error())
			return
		}
	default:
		writeErr(w, http.StatusBadRequest, "invalid_type", "type must be 'ysf' or 'fcs'")
		return
	}
	writeOK(w)
}

// apiUnlink handles POST /api/v1/modes/ysf/unlink.
func (h *handlers) apiUnlink(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.mgr.unlink(ctx); err != nil {
		writeErr(w, http.StatusBadGateway, "helper_failed", err.Error())
		return
	}
	writeOK(w)
}

// eventsYSF handles GET /events/ysf. Subscribes the caller to the shared
// "ysf" channel; live frames are produced by runEventProducer (events.go).
func (h *handlers) eventsYSF(w http.ResponseWriter, r *http.Request) {
	if h.deps.SSE == nil {
		http.Error(w, "sse disabled", http.StatusServiceUnavailable)
		return
	}
	ch := h.deps.SSE.Channel("ysf")
	lastEventID := r.Header.Get("Last-Event-ID")
	initial := func(cl *sse.Client) error {
		// Emit an empty snapshot so the browser always sees a hello frame
		// even before the first log line arrives.
		return cl.Send("ysf.snapshot", map[string]any{"linked": false})
	}
	if err := ch.Subscribe(r.Context(), w, lastEventID, initial); err != nil {
		h.log.Debug("events/ysf closed", "err", err)
	}
}

// parseLinkArgs accepts either application/json or form-encoded body and
// returns the parsed type/id pair.
func parseLinkArgs(r *http.Request) (mgrLinkArgs, error) {
	var out mgrLinkArgs
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&out); err != nil {
			return out, err
		}
		return out, nil
	}
	if err := r.ParseForm(); err != nil {
		return out, err
	}
	out.Type = r.FormValue("type")
	out.ID = r.FormValue("id")
	return out, nil
}

// writeOK emits the canonical `{"ok":true}` success envelope.
func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

// writeErr emits the canonical `{"error":{"code":..,"message":..}}`
// failure envelope. status is the HTTP status code (400 for input errors,
// 502 for helper/downstream failures).
func writeErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{"code": code, "message": msg},
	})
}
