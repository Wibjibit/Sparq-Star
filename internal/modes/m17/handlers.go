package m17

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type pageData struct {
	Title     string
	NavKey    string
	CSRFToken string
}

// page handles GET /modes/m17. The template is static-ish — the live state
// is driven by /events/m17 once connected.
func (m *manager) page(w http.ResponseWriter, _ *http.Request) {
	data := pageData{
		Title:     "M17",
		NavKey:    "modes",
		CSRFToken: m.deps.CSRFToken,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := m.deps.Renderer.Render(w, "pages/modes_m17.html", data); err != nil {
		if m.deps.Log != nil {
			m.deps.Log.Error("modes/m17: render failed", "err", err)
		}
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// apiEnable handles POST /api/v1/modes/m17/enable. Clears the pause flag.
func (m *manager) apiEnable(w http.ResponseWriter, r *http.Request) {
	if err := m.callSetPaused(r.Context(), false); err != nil {
		writeJSONErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": true})
}

// apiDisable handles POST /api/v1/modes/m17/disable. Sets the pause flag.
func (m *manager) apiDisable(w http.ResponseWriter, r *http.Request) {
	if err := m.callSetPaused(r.Context(), true); err != nil {
		writeJSONErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
}

type linkReq struct {
	Target string `json:"target"`
}

// apiLink handles POST /api/v1/modes/m17/link. Accepts JSON or form-encoded.
func (m *manager) apiLink(w http.ResponseWriter, r *http.Request) {
	req, err := parseLinkRequest(r)
	if err != nil {
		writeJSONErr(w, http.StatusBadRequest, err.Error())
		return
	}
	target, err := validateTarget(req.Target)
	if err != nil {
		writeJSONErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := m.callLink(r.Context(), target); err != nil {
		status := http.StatusBadGateway
		msg := err.Error()
		if isPortUnresolved(err) {
			status = http.StatusServiceUnavailable
			msg = "M17 RemoteCommand not configured — set [Remote Commands] Port in /config/m17gateway"
		}
		writeJSONErr(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"target": target, "linked": true})
}

// apiUnlink handles POST /api/v1/modes/m17/unlink.
func (m *manager) apiUnlink(w http.ResponseWriter, r *http.Request) {
	if err := m.callUnlink(r.Context()); err != nil {
		status := http.StatusBadGateway
		msg := err.Error()
		if isPortUnresolved(err) {
			status = http.StatusServiceUnavailable
			msg = "M17 RemoteCommand not configured — set [Remote Commands] Port in /config/m17gateway"
		}
		writeJSONErr(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"linked": false})
}

// parseLinkRequest accepts either application/json or form-encoded bodies.
func parseLinkRequest(r *http.Request) (linkReq, error) {
	var out linkReq
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&out); err != nil {
			return out, errors.New("invalid json body")
		}
		return out, nil
	}
	if err := r.ParseForm(); err != nil {
		return out, errors.New("parse form failed")
	}
	out.Target = r.Form.Get("target")
	return out, nil
}

// isPortUnresolved reports whether err came from resolvePort rather than the
// helper call itself. Keep in sync with manager.resolvePort error prefixes.
func isPortUnresolved(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	switch {
	case strings.Contains(s, "m17gateway INI source unavailable"),
		strings.Contains(s, "read m17gateway ini"),
		strings.Contains(s, "decode m17gateway ini"),
		strings.Contains(s, "[Remote Commands] Port not set"),
		strings.Contains(s, "invalid port"):
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}
