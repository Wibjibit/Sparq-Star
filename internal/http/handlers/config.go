package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/parseini"
	"github.com/Wibjibit/Sparq-Star/internal/schema"
)

// ConfigWriter is the subset of helperclient that the config handlers depend
// on. *helperclient.Client satisfies it directly; tests use a fake. The batch
// payload is what enables the shared-field cascade: handlers assemble one or
// more entries and the helper applies them under two-phase staged commit.
type ConfigWriter interface {
	ConfigWrite(ctx context.Context, args helperclient.ConfigWriteArgs) (*helperclient.ConfigWriteResult, error)
}

// INISource reads a daemon's on-disk INI file. Abstracted so tests can inject
// in-memory fixtures without touching /etc.
type INISource interface {
	Read(daemon string) ([]byte, error)
}

// FileINISource reads INIs from disk. Path comes from the daemon descriptor;
// the filename convention is "<daemon-name>.ini" inside INIPath.
type FileINISource struct{}

func (FileINISource) Read(daemon string) ([]byte, error) {
	d, ok := schema.Get(daemon)
	if !ok {
		return nil, fmt.Errorf("unknown daemon %q", daemon)
	}
	desc := d.Descriptor()
	path := filepath.Join(desc.INIPath, desc.Name+".ini")
	return os.ReadFile(path)
}

// SetConfigDeps wires post-construction dependencies so server.go can build
// a Handlers value first and attach the config-edit plumbing once parseini
// and helperclient are ready.
func (h *Handlers) SetConfigDeps(src INISource, writer ConfigWriter) {
	h.INISource = src
	h.ConfigWriter = writer
}

func (h *Handlers) configEditorData(daemon string, values map[string]map[string]string) configPageData {
	d, ok := schema.Get(daemon)
	if !ok {
		return configPageData{}
	}
	desc := d.Descriptor()
	sections := make([]configSection, 0, len(desc.Sections))
	for _, sec := range desc.Sections {
		cs := configSection{Name: sec.Name, Label: sec.Label}
		for _, f := range sec.Fields {
			cf := f
			if v, ok := values[sec.Name][f.INIKey]; ok {
				cf.Value = v
			}
			cs.Fields = append(cs.Fields, cf)
		}
		sections = append(sections, cs)
	}
	return configPageData{
		Name:     desc.Name,
		Label:    desc.Label,
		Sections: sections,
	}
}

type configSection struct {
	Name   string
	Label  string
	Fields []schema.FieldDescriptor
}

type configPageData struct {
	Name     string
	Label    string
	Sections []configSection
}

type configEditorPage struct {
	pageData
	Config configPageData
}

// ConfigEditor handles GET /config/{daemon}. Schema-driven render.
func (h *Handlers) ConfigEditor(w http.ResponseWriter, r *http.Request) {
	daemon := strings.ToLower(r.PathValue("daemon"))
	if daemon == "" {
		http.NotFound(w, r)
		return
	}
	d, ok := schema.Get(daemon)
	if !ok {
		http.NotFound(w, r)
		return
	}
	values := map[string]map[string]string{}
	if h.INISource != nil {
		if raw, err := h.INISource.Read(daemon); err == nil {
			if doc, err := parseini.Decode(raw); err == nil {
				for _, sec := range doc.Sections() {
					inner := map[string]string{}
					for _, k := range doc.Keys(sec) {
						if v, ok := doc.Get(sec, k); ok {
							inner[k] = v
						}
					}
					values[sec] = inner
				}
			}
		}
	}
	base := h.basePage(d.Descriptor().Label+" — Configuration", "config")
	base.Daemon = daemon
	data := configEditorPage{pageData: base, Config: h.configEditorData(daemon, values)}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Renderer.Render(w, "pages/config_editor.html", data); err != nil {
		if h.Log != nil {
			h.Log.Error("render failed", "err", err)
		}
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// APIConfigGet handles GET /api/v1/config/{daemon}.
func (h *Handlers) APIConfigGet(w http.ResponseWriter, r *http.Request) {
	daemon := strings.ToLower(r.PathValue("daemon"))
	d, ok := schema.Get(daemon)
	if !ok {
		writeJSONErr(w, http.StatusNotFound, "unknown daemon")
		return
	}
	values := map[string]map[string]string{}
	if h.INISource != nil {
		raw, err := h.INISource.Read(daemon)
		if err == nil {
			doc, err := parseini.Decode(raw)
			if err == nil {
				for _, sec := range doc.Sections() {
					inner := map[string]string{}
					for _, k := range doc.Keys(sec) {
						if v, ok := doc.Get(sec, k); ok {
							inner[k] = v
						}
					}
					values[sec] = inner
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"daemon": d.Descriptor().Name,
		"schema": d.Descriptor(),
		"values": values,
	})
}

type configPutReq struct {
	Values  map[string]map[string]string `json:"values"`
	Restart string                       `json:"restart,omitempty"`
}

// APIConfigPreview handles POST /api/v1/config/{daemon}/preview.
func (h *Handlers) APIConfigPreview(w http.ResponseWriter, r *http.Request) {
	daemon := strings.ToLower(r.PathValue("daemon"))
	d, ok := schema.Get(daemon)
	if !ok {
		writeJSONErr(w, http.StatusNotFound, "unknown daemon")
		return
	}
	req, err := h.parsePutRequest(r)
	if err != nil {
		writeJSONErr(w, http.StatusBadRequest, err.Error())
		return
	}
	errs := validateValues(d.Descriptor(), req.Values)
	if len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": errs})
		return
	}

	before, after, secrets := h.buildDocs(daemon, d.Descriptor(), req.Values)
	unified := unifiedDiff(before, after, secrets)

	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		err := h.Renderer.RenderPartial(w, "partials/diff_preview.html", map[string]any{
			"UnifiedDiff": unified,
			"Secrets":     secrets,
		})
		if err != nil && h.Log != nil {
			h.Log.Error("render diff failed", "err", err)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"daemon":        d.Descriptor().Name,
		"would_restart": string(d.Descriptor().Restart),
		"diff":          map[string]any{"unified": unified},
	})
}

// APIConfigPut handles PUT /api/v1/config/{daemon}.
func (h *Handlers) APIConfigPut(w http.ResponseWriter, r *http.Request) {
	daemon := strings.ToLower(r.PathValue("daemon"))
	d, ok := schema.Get(daemon)
	if !ok {
		writeJSONErr(w, http.StatusNotFound, "unknown daemon")
		return
	}
	req, err := h.parsePutRequest(r)
	if err != nil {
		writeJSONErr(w, http.StatusBadRequest, err.Error())
		return
	}
	errs := validateValues(d.Descriptor(), req.Values)
	if len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": errs})
		return
	}
	_, after, secrets := h.buildDocs(daemon, d.Descriptor(), req.Values)
	iniText := string(after.Encode())

	if h.ConfigWriter == nil {
		writeJSONErr(w, http.StatusServiceUnavailable, "helper not wired")
		return
	}
	restartArg := req.Restart
	if restartArg == "" {
		restartArg = string(d.Descriptor().Restart)
	}

	entries := []helperclient.ConfigWriteEntry{{
		Target:  daemon,
		INI:     iniText,
		Restart: restartArg,
	}}
	entries = append(entries, h.cascadeEntries(daemon, d.Descriptor(), req.Values)...)

	result, err := h.ConfigWriter.ConfigWrite(r.Context(), helperclient.ConfigWriteArgs{
		Writes:    entries,
		RequestID: newRequestID(),
	})
	if err != nil {
		writeJSONErr(w, http.StatusBadGateway, err.Error())
		return
	}
	before, _, _ := h.buildDocs(daemon, d.Descriptor(), nil)
	resp := map[string]any{
		"daemon":    daemon,
		"restarted": []string{},
		"secrets":   secrets,
		"diff":      map[string]any{"unified": unifiedDiff(before, after, secrets)},
	}
	if result != nil {
		resp["restarted"] = result.Restarted
		if len(result.AuditIDs) > 0 {
			resp["audit_ids"] = result.AuditIDs
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// cascadeEntries builds extra ConfigWriteEntries for every OTHER daemon that
// carries any shared alias being changed on `primary`. Each cascaded entry
// is the other daemon's current on-disk INI with the shared field updated
// to the new value. Shipping them in one batch lets the helper's two-phase
// staged commit apply or reject the whole set atomically.
func (h *Handlers) cascadeEntries(primary string, desc schema.DaemonDescriptor, values map[string]map[string]string) []helperclient.ConfigWriteEntry {
	if h.INISource == nil {
		return nil
	}
	sharedChanges := map[string]string{}
	for _, sec := range desc.Sections {
		for _, f := range sec.Fields {
			if f.Shared == "" {
				continue
			}
			if v, ok := values[sec.Name][f.INIKey]; ok {
				sharedChanges[f.Shared] = v
			}
		}
	}
	if len(sharedChanges) == 0 {
		return nil
	}
	sharedMap := schema.SharedFieldMap()
	targets := map[string]struct{}{}
	for alias := range sharedChanges {
		for _, otherName := range sharedMap[alias] {
			if otherName == primary {
				continue
			}
			targets[otherName] = struct{}{}
		}
	}
	names := make([]string, 0, len(targets))
	for n := range targets {
		names = append(names, n)
	}
	sort.Strings(names)

	var out []helperclient.ConfigWriteEntry
	for _, otherName := range names {
		other, ok := schema.Get(otherName)
		if !ok {
			continue
		}
		raw, err := h.INISource.Read(otherName)
		if err != nil {
			continue
		}
		doc, err := parseini.Decode(raw)
		if err != nil {
			continue
		}
		otherDesc := other.Descriptor()
		for _, sec := range otherDesc.Sections {
			for _, f := range sec.Fields {
				if f.Shared == "" {
					continue
				}
				if nv, ok := sharedChanges[f.Shared]; ok {
					doc.Set(sec.Name, f.INIKey, nv)
				}
			}
		}
		out = append(out, helperclient.ConfigWriteEntry{
			Target:  otherName,
			INI:     string(doc.Encode()),
			Restart: string(otherDesc.Restart),
		})
	}
	return out
}

func newRequestID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("cfg-fallback-%d", os.Getpid())
	}
	return "cfg-" + hex.EncodeToString(b[:])
}

func (h *Handlers) parsePutRequest(r *http.Request) (configPutReq, error) {
	var out configPutReq
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&out); err != nil {
			return out, fmt.Errorf("invalid json: %w", err)
		}
		return out, nil
	}
	if err := r.ParseForm(); err != nil {
		return out, fmt.Errorf("parse form: %w", err)
	}
	out.Values = map[string]map[string]string{}
	for k, v := range r.Form {
		if k == "restart" {
			if len(v) > 0 {
				out.Restart = v[0]
			}
			continue
		}
		dot := strings.IndexByte(k, '.')
		if dot <= 0 {
			continue
		}
		sec := k[:dot]
		key := k[dot+1:]
		if out.Values[sec] == nil {
			out.Values[sec] = map[string]string{}
		}
		if len(v) > 0 {
			out.Values[sec][key] = v[0]
		}
	}
	return out, nil
}

// buildDocs returns before (on-disk INI), after (with req values applied),
// and a sorted list of "Section.Key" paths for secret redaction.
func (h *Handlers) buildDocs(daemon string, desc schema.DaemonDescriptor, values map[string]map[string]string) (*parseini.Doc, *parseini.Doc, []string) {
	var before *parseini.Doc
	if h.INISource != nil {
		if raw, err := h.INISource.Read(daemon); err == nil {
			if doc, err := parseini.Decode(raw); err == nil {
				before = doc
			}
		}
	}
	if before == nil {
		d, _ := parseini.Decode([]byte{})
		before = d
	}
	rawAfter := append([]byte{}, before.Encode()...)
	after, _ := parseini.Decode(rawAfter)

	var secrets []string
	for _, sec := range desc.Sections {
		for _, f := range sec.Fields {
			if f.Secret {
				secrets = append(secrets, sec.Name+"."+f.INIKey)
			}
			if v, ok := values[sec.Name][f.INIKey]; ok {
				after.Set(sec.Name, f.INIKey, v)
			}
		}
	}
	sort.Strings(secrets)
	return before, after, secrets
}

// validateValues runs per-field min/max/pattern/required/enum checks.
// Returned map keys are "Section.Key"; values are human error strings.
func validateValues(desc schema.DaemonDescriptor, vals map[string]map[string]string) map[string]string {
	out := map[string]string{}
	for _, sec := range desc.Sections {
		for _, f := range sec.Fields {
			v, present := vals[sec.Name][f.INIKey]
			path := sec.Name + "." + f.INIKey
			if !present {
				continue
			}
			if f.Required && strings.TrimSpace(v) == "" {
				out[path] = "required"
				continue
			}
			if len(f.Enum) > 0 {
				ok := false
				for _, e := range f.Enum {
					if e == v {
						ok = true
						break
					}
				}
				if !ok {
					out[path] = "value not in enum"
					continue
				}
			}
			if f.Pattern != "" {
				re, err := regexp.Compile(f.Pattern)
				if err == nil && !re.MatchString(v) {
					out[path] = "pattern mismatch"
					continue
				}
			}
			if f.Type == schema.TypeInt || f.Type == schema.TypeFloat {
				n, err := strconv.ParseFloat(v, 64)
				if err != nil {
					out[path] = "not numeric"
					continue
				}
				if f.Min != nil && n < *f.Min {
					out[path] = fmt.Sprintf("below min %v", *f.Min)
					continue
				}
				if f.Max != nil && n > *f.Max {
					out[path] = fmt.Sprintf("above max %v", *f.Max)
					continue
				}
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// unifiedDiff produces a minimal line-level unified diff between the
// Encode()d form of before and after. Not a full diff3 — line-by-line,
// sufficient for the "proposed change" pane.
func unifiedDiff(before, after *parseini.Doc, secrets []string) string {
	if before == nil || after == nil {
		return ""
	}
	a := strings.Split(string(before.Encode()), "\n")
	b := strings.Split(string(after.Encode()), "\n")
	secretSet := map[string]struct{}{}
	for _, s := range secrets {
		secretSet[s] = struct{}{}
	}

	var out strings.Builder
	var curSection string
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		var la, lb string
		if i < len(a) {
			la = a[i]
		}
		if i < len(b) {
			lb = b[i]
		}
		if trim := strings.TrimSpace(lb); strings.HasPrefix(trim, "[") && strings.HasSuffix(trim, "]") {
			curSection = strings.TrimSuffix(strings.TrimPrefix(trim, "["), "]")
		}
		if la == lb {
			out.WriteString("  " + la + "\n")
			continue
		}
		if la != "" {
			out.WriteString("- " + redactLine(la, curSection, secretSet) + "\n")
		}
		if lb != "" {
			out.WriteString("+ " + redactLine(lb, curSection, secretSet) + "\n")
		}
	}
	return out.String()
}

func redactLine(line, section string, secrets map[string]struct{}) string {
	eq := strings.IndexByte(line, '=')
	if eq <= 0 {
		return line
	}
	key := strings.TrimSpace(line[:eq])
	path := section + "." + key
	if _, ok := secrets[path]; ok {
		return line[:eq+1] + "••••••••"
	}
	return line
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

var _ = errors.New
