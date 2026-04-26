package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/http/render"
)

type fakeINI struct{ data map[string]string }

func (f fakeINI) Read(daemon string) ([]byte, error) {
	if v, ok := f.data[daemon]; ok {
		return []byte(v), nil
	}
	return nil, io.EOF
}

type fakeWriter struct {
	gotArgs   helperclient.ConfigWriteArgs
	restarted []string
	auditIDs  []int64
	err       error
}

func (f *fakeWriter) ConfigWrite(_ context.Context, args helperclient.ConfigWriteArgs) (*helperclient.ConfigWriteResult, error) {
	f.gotArgs = args
	if f.err != nil {
		return nil, f.err
	}
	return &helperclient.ConfigWriteResult{
		Applied:   true,
		Restarted: f.restarted,
		AuditIDs:  f.auditIDs,
	}, nil
}

func newConfigTestHandlers(t *testing.T) *Handlers {
	t.Helper()
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	return &Handlers{Renderer: r, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

func TestAPIConfigGet_UnknownDaemon(t *testing.T) {
	h := newConfigTestHandlers(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config/bogus", nil)
	req.SetPathValue("daemon", "bogus")
	rec := httptest.NewRecorder()
	h.APIConfigGet(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status=%d", rec.Code)
	}
}

func TestAPIConfigGet_KnownDaemon(t *testing.T) {
	h := newConfigTestHandlers(t)
	h.INISource = fakeINI{data: map[string]string{
		"aprsgateway": "[General]\nCallsign=W1ABC\n",
	}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/config/aprsgateway", nil)
	req.SetPathValue("daemon", "aprsgateway")
	rec := httptest.NewRecorder()
	h.APIConfigGet(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["daemon"] != "aprsgateway" {
		t.Errorf("daemon=%v", out["daemon"])
	}
	if out["schema"] == nil || out["values"] == nil {
		t.Errorf("missing fields: %v", out)
	}
}

func TestAPIConfigPreview_ValidationError(t *testing.T) {
	h := newConfigTestHandlers(t)
	h.INISource = fakeINI{data: map[string]string{"aprsgateway": ""}}
	body := `{"values":{"APRS-IS":{"Password":"notnumeric"}}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/aprsgateway/preview", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("daemon", "aprsgateway")
	rec := httptest.NewRecorder()
	h.APIConfigPreview(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAPIConfigPreview_JSONDiff(t *testing.T) {
	h := newConfigTestHandlers(t)
	h.INISource = fakeINI{data: map[string]string{
		"aprsgateway": "[General]\nCallsign=W1ABC\n",
	}}
	body := `{"values":{"General":{"Callsign":"K9ZZZ"}}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/config/aprsgateway/preview", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetPathValue("daemon", "aprsgateway")
	rec := httptest.NewRecorder()
	h.APIConfigPreview(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "K9ZZZ") {
		t.Errorf("missing proposed value; body=%s", rec.Body.String())
	}
}

func TestAPIConfigPut_CallsWriter(t *testing.T) {
	h := newConfigTestHandlers(t)
	// aprsgateway carries shared=callsign and shared=aprs_passcode, so a
	// Callsign change will cascade to every other callsign-bearing daemon
	// that has an on-disk INI visible to the INISource. Supply only the
	// primary here so the fakeINI returns io.EOF for other daemons and
	// they are silently skipped — this test only asserts the primary.
	h.INISource = fakeINI{data: map[string]string{"aprsgateway": "[General]\n"}}
	fw := &fakeWriter{restarted: []string{"aprsgateway"}, auditIDs: []int64{42}}
	h.ConfigWriter = fw
	body := `{"values":{"General":{"Callsign":"K9ZZZ"}}}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/config/aprsgateway", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("daemon", "aprsgateway")
	rec := httptest.NewRecorder()
	h.APIConfigPut(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(fw.gotArgs.Writes) == 0 {
		t.Fatalf("no writes recorded")
	}
	primary := fw.gotArgs.Writes[0]
	if primary.Target != "aprsgateway" {
		t.Errorf("primary.target=%q", primary.Target)
	}
	if !strings.Contains(primary.INI, "K9ZZZ") {
		t.Errorf("primary.ini=%q", primary.INI)
	}
	if fw.gotArgs.RequestID == "" {
		t.Errorf("request_id empty")
	}
}

// TestAPIConfigPut_CascadesSharedField confirms that changing a Shared
// field (Callsign) on one daemon produces additional ConfigWriteEntries
// for every other daemon in SharedFieldMap()["callsign"] whose INI is
// readable, with the new value applied. The whole batch ships in one
// helper call so two-phase commit gives all-or-nothing semantics.
func TestAPIConfigPut_CascadesSharedField(t *testing.T) {
	h := newConfigTestHandlers(t)
	// Provide on-disk INIs for a handful of callsign-bearing daemons so
	// the cascade has somewhere to land. Any daemon not in the map is
	// skipped (io.EOF from fakeINI), which is the graceful path.
	h.INISource = fakeINI{data: map[string]string{
		"mmdvmhost":   "[General]\nCallsign=W1ABC\n",
		"dmrgateway":  "[General]\nCallsign=W1ABC\n",
		"ysfgateway":  "[General]\nCallsign=W1ABC\n",
		"aprsgateway": "[General]\nCallsign=W1ABC\n",
	}}
	fw := &fakeWriter{}
	h.ConfigWriter = fw
	body := `{"values":{"General":{"Callsign":"K9ZZZ"}}}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/config/mmdvmhost", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("daemon", "mmdvmhost")
	rec := httptest.NewRecorder()
	h.APIConfigPut(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(fw.gotArgs.Writes) < 2 {
		t.Fatalf("expected cascade (>=2 writes), got %d: %+v", len(fw.gotArgs.Writes), fw.gotArgs.Writes)
	}
	if fw.gotArgs.Writes[0].Target != "mmdvmhost" {
		t.Errorf("primary target=%q", fw.gotArgs.Writes[0].Target)
	}
	seen := map[string]string{}
	for _, e := range fw.gotArgs.Writes {
		seen[e.Target] = e.INI
	}
	for _, name := range []string{"dmrgateway", "ysfgateway", "aprsgateway"} {
		ini, ok := seen[name]
		if !ok {
			t.Errorf("cascade missing %s", name)
			continue
		}
		if !strings.Contains(ini, "K9ZZZ") {
			t.Errorf("cascade %s did not receive new callsign: %q", name, ini)
		}
	}
}

func TestAPIConfigPut_HelperError(t *testing.T) {
	h := newConfigTestHandlers(t)
	h.INISource = fakeINI{data: map[string]string{"aprsgateway": "[General]\n"}}
	fw := &fakeWriter{err: io.ErrUnexpectedEOF}
	h.ConfigWriter = fw
	body := `{"values":{"General":{"Callsign":"K9ZZZ"}}}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/config/aprsgateway", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("daemon", "aprsgateway")
	rec := httptest.NewRecorder()
	h.APIConfigPut(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Errorf("status=%d", rec.Code)
	}
}

func TestAPIConfigPut_NoWriter(t *testing.T) {
	h := newConfigTestHandlers(t)
	h.INISource = fakeINI{data: map[string]string{"aprsgateway": ""}}
	body := `{"values":{}}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/config/aprsgateway", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("daemon", "aprsgateway")
	rec := httptest.NewRecorder()
	h.APIConfigPut(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status=%d", rec.Code)
	}
}
