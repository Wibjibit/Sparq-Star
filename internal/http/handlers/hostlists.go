// Hostlists HTTP surface — list installed hostlists, render one parsed,
// and kick a refresh run.
//
// The three routes are defined in Plans/api-contracts.md §5 (Updates &
// hostlists). Refreshing delegates to helperclient.HostlistsRefresh,
// which RPCs into the privileged Rust helper. Reading hostlists is a
// plain filesystem op served by sparq-web directly.

package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
)

// DefaultInstallDir is where MMDVMHost and friends expect the canonical
// hostfiles to live — it's what `wpsd-hostfile-update` writes to and
// what MMDVMHost reads from. Kept as a package-level default so tests
// can point handlers at a tempdir via HandlersHostlistsDir.
const DefaultInstallDir = "/usr/local/etc"

// HostlistsRefresher is the subset of *helperclient.Client the refresh
// handler depends on. *helperclient.Client satisfies it directly; tests
// use a fake.
type HostlistsRefresher interface {
	HostlistsRefresh(ctx context.Context, args helperclient.HostlistsRefreshArgs) (*helperclient.HostlistsRefreshResult, error)
}

// HostlistIndexEntry is one row in the /api/v1/hostlists index view.
type HostlistIndexEntry struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	MtimeUnix int64  `json:"mtime"`
	SHA256Hex string `json:"sha256_hex,omitempty"`
	Installed bool   `json:"installed"`
}

// HostlistRow is one parsed row from a hostlist file. Fields are
// optional — not every format carries every column — so the JSON
// serialiser omits empties.
type HostlistRow struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	Address  string `json:"addr,omitempty"`
	Port     string `json:"port,omitempty"`
	Callsign string `json:"callsign,omitempty"`
	Module   string `json:"module,omitempty"`
	Raw      string `json:"raw"`
}

// installDir returns the effective install directory, honouring a
// per-handler override for tests.
func (h *Handlers) installDir() string {
	if h.HostlistsDir != "" {
		return h.HostlistsDir
	}
	return DefaultInstallDir
}

// APIHostlistsIndex handles GET /api/v1/hostlists — stat every
// canonical file and return metadata (size, mtime, sha256_hex). Files
// that aren't installed yet appear with installed=false and no hash.
func (h *Handlers) APIHostlistsIndex(w http.ResponseWriter, _ *http.Request) {
	dir := h.installDir()
	out := make([]HostlistIndexEntry, 0, len(helperclient.CanonicalHostFiles))
	for _, name := range helperclient.CanonicalHostFiles {
		p := filepath.Join(dir, name)
		fi, err := os.Stat(p)
		if err != nil {
			out = append(out, HostlistIndexEntry{Name: name, Installed: false})
			continue
		}
		entry := HostlistIndexEntry{
			Name:      name,
			Size:      fi.Size(),
			MtimeUnix: fi.ModTime().Unix(),
			Installed: true,
		}
		if data, err := os.ReadFile(p); err == nil {
			sum := sha256.Sum256(data)
			entry.SHA256Hex = hex.EncodeToString(sum[:])
		}
		out = append(out, entry)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"upstream": helperclient.UpstreamURL,
		"files":    out,
	})
}

// APIHostlistGet handles GET /api/v1/hostlists/{name} — parse one
// canonical hostlist into structured rows for the reflector picker.
func (h *Handlers) APIHostlistGet(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !helperclient.IsCanonicalHostFile(name) {
		writeJSONErr(w, http.StatusNotFound, "unknown hostlist")
		return
	}
	dir := h.installDir()
	path := filepath.Join(dir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeJSONErr(w, http.StatusNotFound, "hostlist not installed")
			return
		}
		writeJSONErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	rows := parseHostlist(name, string(data))
	writeJSON(w, http.StatusOK, map[string]any{
		"name":  name,
		"count": len(rows),
		"rows":  rows,
	})
}

// APIHostlistsRefresh handles POST /api/v1/hostlists/refresh. CSRF is
// already enforced by middleware; we just parse the body, delegate to
// the helper, and fan out SSE progress frames along the way.
func (h *Handlers) APIHostlistsRefresh(w http.ResponseWriter, r *http.Request) {
	if h.HelperHostlists == nil {
		writeJSONErr(w, http.StatusServiceUnavailable, "helper not wired")
		return
	}
	var req struct {
		Force bool     `json:"force"`
		Files []string `json:"files"`
	}
	if r.Body != nil {
		_ = decodeJSON(r, &req)
	}
	args := helperclient.HostlistsRefreshArgs{Force: req.Force, Files: req.Files}

	// If the SSE hub is available, signal a refresh start so the UI can
	// show a spinner. The helper doesn't stream its own progress back
	// over the UDS today; we emit `download`, `verify`, and `done`
	// markers bookending the helper RPC.
	hub := h.SSE
	if hub != nil {
		hub.Channel(HostlistsRefreshChannel).Publish("progress", map[string]any{
			"phase":       "download",
			"bytes_done":  0,
			"bytes_total": 0,
		})
	}

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	result, err := h.HelperHostlists.HostlistsRefresh(ctx, args)
	if err != nil {
		if hub != nil {
			hub.Channel(HostlistsRefreshChannel).Publish("error", map[string]any{
				"error": err.Error(),
			})
		}
		writeJSONErr(w, http.StatusBadGateway, err.Error())
		return
	}

	if hub != nil {
		for _, f := range result.FilesUpdated {
			hub.Channel(HostlistsRefreshChannel).Publish("progress", map[string]any{
				"phase": "verify",
				"file":  f,
				"ok":    result.SHA256Verified,
			})
		}
		hub.Channel(HostlistsRefreshChannel).Publish("done", map[string]any{
			"files_updated":    result.FilesUpdated,
			"sha256_verified":  result.SHA256Verified,
			"duration_ms":      result.DurationMs,
			"bytes_downloaded": result.BytesDownloaded,
			"job_id":           result.JobID,
		})
	}
	writeJSON(w, http.StatusOK, result)
}

// EventsHostlistsRefresh handles GET /events/hostlists-refresh. The
// channel is named and shared — concurrent refreshes share progress
// frames, which is the correct behaviour for a single-admin hotspot.
func (h *Handlers) EventsHostlistsRefresh(w http.ResponseWriter, r *http.Request) {
	if h.SSE == nil {
		http.Error(w, "sse disabled", http.StatusServiceUnavailable)
		return
	}
	ch := h.SSE.Channel(HostlistsRefreshChannel)
	lastEventID := r.Header.Get("Last-Event-ID")
	if err := ch.Subscribe(r.Context(), w, lastEventID, nil); err != nil && h.Log != nil {
		h.Log.Debug("events/hostlists-refresh closed", "err", err)
	}
}

// HostlistsRefreshChannel is the named SSE channel used by refresh
// progress frames. Exported for use from tests and from the hub at
// shutdown.
const HostlistsRefreshChannel = "hostlists-refresh"

// parseHostlist dispatches to the per-format parser for the given name.
// Legacy formats all have the same shape-family (id;name;host;port or
// id name host port), so one tokenising helper handles most of them.
func parseHostlist(name, text string) []HostlistRow {
	switch name {
	case "YSFHosts.txt", "XLXHosts.txt", "APRSHosts.txt":
		return parseSemicolonDelimited(text)
	case "DMR_Hosts.txt":
		return parseDMRHosts(text)
	case "P25Hosts.txt", "NXDNHosts.txt":
		return parseWhitespaceDelimited(text, []string{"id", "name", "addr", "port"})
	case "DCS_Hosts.txt", "DPlus_Hosts.txt", "DExtra_Hosts.txt", "CCS_Hosts.txt":
		return parseDStarReflectorList(text)
	default:
		return parseGeneric(text)
	}
}

// parseSemicolonDelimited handles YSF/XLX/APRS-style `id;name;addr;port;...`.
func parseSemicolonDelimited(text string) []HostlistRow {
	var out []HostlistRow
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		parts := strings.Split(line, ";")
		row := HostlistRow{Raw: line}
		if len(parts) > 0 {
			row.ID = strings.TrimSpace(parts[0])
		}
		if len(parts) > 1 {
			row.Name = strings.TrimSpace(parts[1])
		}
		if len(parts) > 2 {
			row.Address = strings.TrimSpace(parts[2])
		}
		if len(parts) > 3 {
			row.Port = strings.TrimSpace(parts[3])
		}
		if row.ID == "" {
			continue
		}
		out = append(out, row)
	}
	return out
}

// parseWhitespaceDelimited handles P25/NXDN's `id name addr port` rows.
func parseWhitespaceDelimited(text string, _cols []string) []HostlistRow {
	var out []HostlistRow
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		f := strings.Fields(line)
		row := HostlistRow{Raw: line}
		if len(f) > 0 {
			row.ID = f[0]
		}
		if len(f) > 1 {
			row.Name = f[1]
		}
		if len(f) > 2 {
			row.Address = f[2]
		}
		if len(f) > 3 {
			row.Port = f[3]
		}
		if row.ID == "" {
			continue
		}
		out = append(out, row)
	}
	return out
}

// parseDMRHosts handles DMR_Hosts.txt rows — whitespace-separated with
// per-prefix layout: `XLX_<nnn> xlx <addr> <port> <password>`, plus
// BrandMaster/TGIF-style entries. We capture id+name+addr+port and
// round-trip the raw line.
func parseDMRHosts(text string) []HostlistRow {
	var out []HostlistRow
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		f := strings.Fields(line)
		row := HostlistRow{Raw: line}
		if len(f) > 0 {
			row.ID = f[0]
		}
		if len(f) > 1 {
			row.Name = f[1]
		}
		// DMR_Hosts.txt's `<id> <category> <addr> <port> ...` places the
		// host in column 3 (index 2) for XLX/BM/HB rows.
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

// parseDStarReflectorList handles DCS/DPlus/DExtra/CCS rows. In the
// WPSD format these begin with the reflector prefix in column 0
// (`DCS001`, `REF001`, `XRF001`, etc.); legacy PHP only renders the
// first 6 chars and ignores everything after. We keep the raw line,
// extract the reflector token as ID, and try to surface addr/port when
// they're space-separated.
func parseDStarReflectorList(text string) []HostlistRow {
	var out []HostlistRow
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		f := strings.Fields(line)
		row := HostlistRow{Raw: line}
		if len(f) > 0 {
			row.ID = f[0]
		}
		if len(f) > 1 {
			row.Address = f[1]
		}
		if len(f) > 2 {
			row.Port = f[2]
		}
		out = append(out, row)
	}
	return out
}

// parseGeneric is the fallback for hostlists whose structure we don't
// model (BM_TGs.json, groups.txt, user.csv, DMRIds.dat). Each non-blank
// line becomes one row with only Raw populated.
func parseGeneric(text string) []HostlistRow {
	var out []HostlistRow
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		out = append(out, HostlistRow{Raw: line})
	}
	return out
}

// SortedCanonicalNames returns CanonicalHostFiles alphabetically — the
// order the /api/v1/hostlists index uses to render table rows.
func SortedCanonicalNames() []string {
	out := append([]string(nil), helperclient.CanonicalHostFiles...)
	sort.Strings(out)
	return out
}

// decodeJSON decodes an application/json request body into v. Requests
// with no body or a non-JSON content type are silently ignored — this
// lets the refresh handler accept an empty POST as "refresh all".
func decodeJSON(r *http.Request, v any) error {
	ct := r.Header.Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		return nil
	}
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
