package handlers

import (
	"net/http"
	"strings"
)

// navItem is one entry in the sidebar. Rendered by partials/_sidebar.html.
type navItem struct {
	Key   string
	Label string
	Icon  string
	Href  string
}

// modeCard is one entry on the Modes index. Rendered as an anchor card.
type modeCard struct {
	Slug  string
	Name  string
	Href  string
	Blurb string
}

// daemonRow is one entry in the Config index table.
type daemonRow struct {
	Name string
	Href string
}

// pageData is the struct passed to every page template. Every field is
// filled in for every page so templates can reference them unconditionally.
type pageData struct {
	Title     string
	Subtitle  string
	NavKey    string
	Nav       []navItem
	Modes     []modeCard
	Daemons   []daemonRow
	Daemon    string
	CSRFToken string
}

var defaultNav = []navItem{
	{Key: "dashboard", Label: "Dashboard", Icon: "dashboard", Href: "/"},
	{Key: "modes", Label: "Modes", Icon: "modes", Href: "/modes"},
	{Key: "config", Label: "Configuration", Icon: "configuration", Href: "/config"},
	{Key: "logs", Label: "Logs", Icon: "logs", Href: "/logs"},
	{Key: "system", Label: "System", Icon: "system", Href: "/system"},
	{Key: "admin", Label: "Admin", Icon: "admin", Href: "/admin"},
}

var defaultModes = []modeCard{
	{Slug: "dmr", Name: "DMR", Href: "/modes/dmr", Blurb: "Digital Mobile Radio — TGIF, BrandMeister, TGIF, FreeDMR."},
	{Slug: "dstar", Name: "D-STAR", Href: "/modes/dstar", Blurb: "Icom D-STAR reflectors and ircDDB routing."},
	{Slug: "ysf", Name: "System Fusion", Href: "/modes/ysf", Blurb: "Yaesu System Fusion, YSFReflector, Wires-X."},
	{Slug: "p25", Name: "P25", Href: "/modes/p25", Blurb: "APCO Project 25 Phase 1 reflectors."},
	{Slug: "nxdn", Name: "NXDN", Href: "/modes/nxdn", Blurb: "NXDNReflector, TG routing."},
	{Slug: "m17", Name: "M17", Href: "/modes/m17", Blurb: "Open-source M17 voice protocol."},
	{Slug: "pocsag", Name: "POCSAG", Href: "/modes/pocsag", Blurb: "DAPNET paging bridge."},
}

// daemonSlugs is the canonical list of daemons Sparq edits INIs for.
// Duplicated from Plans/daemon-config-schemas; see config_index.html.
var daemonSlugs = []string{
	"MMDVMHost", "DMRGateway", "YSFGateway", "P25Gateway", "NXDNGateway",
	"DGIdGateway", "DAPNETGateway", "APRSGateway", "M17Gateway",
	"YSF2DMR", "DMR2YSF", "YSF2NXDN", "YSF2P25", "DMR2NXDN", "NXDN2DMR",
	"ircddbgateway", "dstarrepeater", "starnetserver", "timeserver", "pistarremote",
}

func (h *Handlers) basePage(title, navKey string) pageData {
	return pageData{
		Title:     title,
		NavKey:    navKey,
		Nav:       defaultNav,
		CSRFToken: h.CSRFToken,
	}
}

func (h *Handlers) write(w http.ResponseWriter, name string, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Renderer.Render(w, name, data); err != nil {
		h.Log.Error("render failed", "template", name, "err", err)
		// Headers already possibly flushed; we can only try to signal.
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// Dashboard handles GET /.
func (h *Handlers) Dashboard(w http.ResponseWriter, _ *http.Request) {
	h.write(w, "pages/dashboard.html", h.basePage("Dashboard", "dashboard"))
}

// ModesIndex handles GET /modes.
func (h *Handlers) ModesIndex(w http.ResponseWriter, _ *http.Request) {
	data := h.basePage("Modes", "modes")
	data.Modes = defaultModes
	h.write(w, "pages/modes_index.html", data)
}

// ConfigIndex handles GET /config.
func (h *Handlers) ConfigIndex(w http.ResponseWriter, _ *http.Request) {
	data := h.basePage("Configuration", "config")
	data.Daemons = make([]daemonRow, 0, len(daemonSlugs))
	for _, d := range daemonSlugs {
		data.Daemons = append(data.Daemons, daemonRow{
			Name: d,
			Href: "/config/" + strings.ToLower(d),
		})
	}
	h.write(w, "pages/config_index.html", data)
}

// Logs handles GET /logs.
func (h *Handlers) Logs(w http.ResponseWriter, _ *http.Request) {
	h.write(w, "pages/logs.html", h.basePage("Logs", "logs"))
}

// System handles GET /system. The template is mostly Alpine-driven;
// the handler's only job is to emit the shell so the page renders
// before the browser subscribes to /events/system for live telemetry.
// Power (6c) and Wi-Fi (6d) remain stubbed with coming-soon cards.
func (h *Handlers) System(w http.ResponseWriter, _ *http.Request) {
	h.write(w, "pages/system.html", h.basePage("System", "system"))
}

// Admin handles GET /admin.
func (h *Handlers) Admin(w http.ResponseWriter, _ *http.Request) {
	h.write(w, "pages/admin.html", h.basePage("Admin", "admin"))
}
