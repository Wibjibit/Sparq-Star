package p25

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/Wibjibit/Sparq-Star/internal/modes"
)

// P25Host is one parsed entry from P25Hosts.txt. The upstream file is
// whitespace-delimited with columns: <id> <name> <address> <port>
// [optional-tail]. Blank lines and lines starting with '#' are comments.
// See Plans/research-notes/*.md and WPSD WebCode admin/p25_manager.php for
// authoritative format notes; also aligns with
// internal/http/handlers/hostlists.go::parseWhitespaceDelimited.
type P25Host struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Port    string `json:"port"`
}

// navItem is one sidebar entry, mirroring the struct in
// internal/http/handlers/pages.go. Duplicated (small, locked) here so the
// mode package doesn't import an internal handlers struct.
type navItem struct {
	Key   string
	Label string
	Icon  string
	Href  string
}

// defaultNav mirrors handlers.defaultNav — any update to the sidebar must
// stay in sync there.
var defaultNav = []navItem{
	{Key: "dashboard", Label: "Dashboard", Icon: "dashboard", Href: "/"},
	{Key: "modes", Label: "Modes", Icon: "modes", Href: "/modes"},
	{Key: "config", Label: "Configuration", Icon: "configuration", Href: "/config"},
	{Key: "logs", Label: "Logs", Icon: "logs", Href: "/logs"},
	{Key: "system", Label: "System", Icon: "system", Href: "/system"},
	{Key: "admin", Label: "Admin", Icon: "admin", Href: "/admin"},
}

// modesPageData is the value passed to pages/modes_p25.html.
type modesPageData struct {
	Title     string
	Subtitle  string
	NavKey    string
	Nav       []navItem
	CSRFToken string
	Hosts     []P25Host
	// LoadErr is non-empty when P25Hosts.txt was expected but couldn't be
	// read/parsed. The template surfaces it via the _error partial.
	LoadErr string
}

// handlers wraps Manager with the HTTP adapters. One per Register call; not
// shared across mounts.
type handlers struct {
	deps modes.Deps
	mgr  *Manager
}

func newHandlers(deps modes.Deps) *handlers {
	return &handlers{deps: deps, mgr: NewManager(deps)}
}

// Page handles GET /modes/p25.
func (h *handlers) Page(w http.ResponseWriter, _ *http.Request) {
	data := modesPageData{
		Title:     "P25",
		NavKey:    "modes",
		Nav:       defaultNav,
		CSRFToken: h.deps.CSRFToken,
	}
	hosts, err := h.loadHosts()
	if err != nil {
		data.LoadErr = err.Error()
	}
	data.Hosts = hosts
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if h.deps.Renderer == nil {
		http.Error(w, "renderer not wired", http.StatusInternalServerError)
		return
	}
	if err := h.deps.Renderer.Render(w, "pages/modes_p25.html", data); err != nil {
		if h.deps.Log != nil {
			h.deps.Log.Error("p25: render failed", "err", err)
		}
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// loadHosts reads P25Hosts.txt from the HostlistsDir and parses it. Returns
// (nil, nil) when the file is absent — the UI renders an empty state.
func (h *handlers) loadHosts() ([]P25Host, error) {
	dir := h.deps.HostlistsDir
	if dir == "" {
		dir = "/usr/local/etc"
	}
	path := filepath.Join(dir, "P25Hosts.txt")
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	hosts := ParseP25Hosts(string(raw))
	sort.Slice(hosts, func(i, j int) bool {
		ni, erri := strconv.Atoi(hosts[i].ID)
		nj, errj := strconv.Atoi(hosts[j].ID)
		if erri == nil && errj == nil {
			return ni < nj
		}
		return hosts[i].ID < hosts[j].ID
	})
	return hosts, nil
}

// ParseP25Hosts parses P25Hosts.txt content into structured rows.
//
// Format (whitespace-delimited, one entry per line):
//
//	<tg-id> <name> <address> <port>  [optional trailing columns]
//
// Comments are lines where the first non-whitespace character is '#'; blank
// lines are skipped. IDs are numeric strings. Names may contain no spaces
// (legacy convention: "_" used as word separator).
func ParseP25Hosts(text string) []P25Host {
	var out []P25Host
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 1 {
			continue
		}
		row := P25Host{ID: f[0]}
		if len(f) > 1 {
			row.Name = f[1]
		}
		if len(f) > 2 {
			row.Address = f[2]
		}
		if len(f) > 3 {
			row.Port = f[3]
		}
		out = append(out, row)
	}
	return out
}

// APIEnable handles POST /api/v1/modes/p25/enable.
func (h *handlers) APIEnable(w http.ResponseWriter, r *http.Request) {
	if err := h.mgr.SetEnabled(r.Context(), true); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeOK(w)
}

// APIDisable handles POST /api/v1/modes/p25/disable.
func (h *handlers) APIDisable(w http.ResponseWriter, r *http.Request) {
	if err := h.mgr.SetEnabled(r.Context(), false); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeOK(w)
}

type linkReq struct {
	TG    uint32 `json:"tg"`
	TGStr string `json:"talkgroup"`
}

// APILink handles POST /api/v1/modes/p25/link.
func (h *handlers) APILink(w http.ResponseWriter, r *http.Request) {
	tg, err := parseLinkRequest(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.mgr.Link(r.Context(), tg); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeOK(w)
}

// APIUnlink handles POST /api/v1/modes/p25/unlink.
func (h *handlers) APIUnlink(w http.ResponseWriter, r *http.Request) {
	if err := h.mgr.Unlink(r.Context()); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeOK(w)
}

// parseLinkRequest accepts either a JSON body ({"tg":<n>} or
// {"talkgroup":"<n>"}) or a form-encoded body (tg=<n> or talkgroup=<n>).
// Returns a validated 24-bit TG.
func parseLinkRequest(r *http.Request) (uint32, error) {
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		defer r.Body.Close()
		var req linkReq
		dec := json.NewDecoder(r.Body)
		if err := dec.Decode(&req); err != nil {
			return 0, err
		}
		if req.TG != 0 {
			if err := ValidateTG(req.TG); err != nil {
				return 0, err
			}
			return req.TG, nil
		}
		return ParseTG(req.TGStr)
	}
	if err := r.ParseForm(); err != nil {
		return 0, err
	}
	if v := r.PostForm.Get("tg"); v != "" {
		return ParseTG(v)
	}
	return ParseTG(r.PostForm.Get("talkgroup"))
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"message": msg,
		},
	})
}
