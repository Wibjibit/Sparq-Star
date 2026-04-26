package nxdn

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// navItem mirrors handlers.navItem by shape (unexported there, so we
// redeclare locally to satisfy the sidebar partial). Keep in sync with
// internal/http/handlers/pages.go:defaultNav.
type navItem struct {
	Key   string
	Label string
	Icon  string
	Href  string
}

// defaultNav keeps the sidebar consistent with the parent app. Updates
// to the app-level nav should mirror here; a small duplication is
// preferable to exporting the handlers.navItem type solely for modes.
var defaultNav = []navItem{
	{Key: "dashboard", Label: "Dashboard", Icon: "dashboard", Href: "/"},
	{Key: "modes", Label: "Modes", Icon: "modes", Href: "/modes"},
	{Key: "config", Label: "Configuration", Icon: "configuration", Href: "/config"},
	{Key: "logs", Label: "Logs", Icon: "logs", Href: "/logs"},
	{Key: "system", Label: "System", Icon: "system", Href: "/system"},
	{Key: "admin", Label: "Admin", Icon: "admin", Href: "/admin"},
}

// pageData is the minimal struct the modes_nxdn.html template reads.
// Fields mirror the shape used by handlers.pageData but scoped to the
// nxdn package so we don't couple to internal/http/handlers internals.
type pageData struct {
	Title     string
	Subtitle  string
	NavKey    string
	Nav       []navItem
	CSRFToken string
	Hosts     []Host
	Port      uint16
}

// page handles GET /modes/nxdn.
func (m *Manager) page(w http.ResponseWriter, _ *http.Request) {
	hosts, _ := m.loadHosts()
	data := pageData{
		Title:     "NXDN",
		NavKey:    "modes",
		Nav:       defaultNav,
		CSRFToken: m.deps.CSRFToken,
		Hosts:     hosts,
		Port:      m.port,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := m.deps.Renderer.Render(w, "pages/modes_nxdn.html", data); err != nil {
		if m.deps.Log != nil {
			m.deps.Log.Error("nxdn page render", "err", err)
		}
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func writeJSONErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": msg})
}

func writeJSONOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(v)
}

// linkReq is accepted as JSON or as a form with `talkgroup=<n>`.
type linkReq struct {
	TalkGroup uint32 `json:"talkgroup"`
}

// parseLinkReq accepts either a JSON body or a form-encoded body so the
// same route serves HTMX form POSTs and fetch() callers.
func parseLinkReq(r *http.Request) (linkReq, error) {
	var out linkReq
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
	v := strings.TrimSpace(r.Form.Get("talkgroup"))
	if v == "" {
		return out, nil
	}
	n, err := strconv.ParseUint(v, 10, 32)
	if err != nil {
		return out, err
	}
	out.TalkGroup = uint32(n)
	return out, nil
}

// apiLink handles POST /api/v1/modes/nxdn/link.
func (m *Manager) apiLink(w http.ResponseWriter, r *http.Request) {
	req, err := parseLinkReq(r)
	if err != nil {
		writeJSONErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := m.link(r.Context(), req.TalkGroup); err != nil {
		writeJSONErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSONOK(w, map[string]any{"linked": req.TalkGroup})
}

// apiUnlink handles POST /api/v1/modes/nxdn/unlink.
func (m *Manager) apiUnlink(w http.ResponseWriter, r *http.Request) {
	if err := m.unlink(r.Context()); err != nil {
		writeJSONErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSONOK(w, map[string]any{"unlinked": true})
}

// apiEnable handles POST /api/v1/modes/nxdn/enable.
func (m *Manager) apiEnable(w http.ResponseWriter, r *http.Request) {
	if err := m.setEnabled(r.Context(), true); err != nil {
		writeJSONErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSONOK(w, map[string]any{"enabled": true})
}

// apiDisable handles POST /api/v1/modes/nxdn/disable.
func (m *Manager) apiDisable(w http.ResponseWriter, r *http.Request) {
	if err := m.setEnabled(r.Context(), false); err != nil {
		writeJSONErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSONOK(w, map[string]any{"enabled": false})
}
