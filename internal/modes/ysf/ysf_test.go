package ysf

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/http/render"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// fakeHelper implements linkClient + the handlerclient bits manager needs.
// Records the last request so assertions can match on verb + arg.
type fakeHelper struct {
	mu       sync.Mutex
	lastVerb helperclient.RcVerb
	lastPort uint16
	lastFlag helperclient.ModeFlag
	lastVal  bool
	err      error
}

func (f *fakeHelper) ModemRemoteCommand(_ context.Context, args helperclient.RcArgs) (*helperclient.RcResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastVerb = args.Verb
	f.lastPort = args.Port
	if f.err != nil {
		return nil, f.err
	}
	return &helperclient.RcResult{Sent: true}, nil
}

func (f *fakeHelper) ModeFlagSet(_ context.Context, args helperclient.ModeFlagSetArgs) (*helperclient.ModeFlagSetResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastFlag = args.Flag
	f.lastVal = args.Value
	if f.err != nil {
		return nil, f.err
	}
	return &helperclient.ModeFlagSetResult{Path: "/etc/ysf_paused", Present: args.Value}, nil
}

// fakeINISource returns a configured [Remote Commands] Port for ysfgateway,
// defaulting to empty data (= use default 6073) for any other key.
type fakeINISource struct{ data map[string][]byte }

func (f *fakeINISource) Read(daemon string) ([]byte, error) {
	if b, ok := f.data[daemon]; ok {
		return b, nil
	}
	return nil, errors.New("not found")
}

func newTestDeps(t *testing.T, fh *fakeHelper) modes.Deps {
	t.Helper()
	rend, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	return modes.Deps{
		Helper:    nil, // unused: manager uses linkClient directly below
		SSE:       sse.NewHub(slog.Default()),
		Renderer:  rend,
		INISource: &fakeINISource{data: map[string][]byte{}},
		Log:       slog.Default(),
		CSRFToken: "test-csrf",
		LogsDir:   t.TempDir(),
	}
}

func newTestHandlers(t *testing.T, fh *fakeHelper, deps modes.Deps) *handlers {
	t.Helper()
	mgr := &manager{
		helper:    fh,
		iniSource: deps.INISource,
		log:       deps.Log,
	}
	return &handlers{deps: deps, log: deps.Log, mgr: mgr}
}

func TestManager_LinkYSF_InvalidReflector(t *testing.T) {
	fh := &fakeHelper{}
	m := &manager{helper: fh, log: slog.Default()}
	if err := m.linkYSF(context.Background(), "abc"); !errors.Is(err, ErrInvalidReflector) {
		t.Fatalf("want ErrInvalidReflector, got %v", err)
	}
	if err := m.linkYSF(context.Background(), "1234"); !errors.Is(err, ErrInvalidReflector) {
		t.Fatalf("4 digits should reject: %v", err)
	}
	if err := m.linkYSF(context.Background(), "123456"); !errors.Is(err, ErrInvalidReflector) {
		t.Fatalf("6 digits should reject: %v", err)
	}
}

func TestManager_LinkYSF_SendsVerb(t *testing.T) {
	fh := &fakeHelper{}
	m := &manager{helper: fh, log: slog.Default()}
	if err := m.linkYSF(context.Background(), "31672"); err != nil {
		t.Fatalf("linkYSF: %v", err)
	}
	if fh.lastVerb.Op != "ysf_link_ysf" {
		t.Errorf("verb.op = %q, want ysf_link_ysf", fh.lastVerb.Op)
	}
	if fh.lastPort != 6073 {
		t.Errorf("port = %d, want default 6073", fh.lastPort)
	}
}

func TestManager_LinkFCS_SendsVerb(t *testing.T) {
	fh := &fakeHelper{}
	m := &manager{helper: fh, log: slog.Default()}
	if err := m.linkFCS(context.Background(), "00290"); err != nil {
		t.Fatalf("linkFCS: %v", err)
	}
	if fh.lastVerb.Op != "ysf_link_fcs" {
		t.Errorf("verb.op = %q, want ysf_link_fcs", fh.lastVerb.Op)
	}
}

func TestManager_Unlink_SendsVerb(t *testing.T) {
	fh := &fakeHelper{}
	m := &manager{helper: fh, log: slog.Default()}
	if err := m.unlink(context.Background()); err != nil {
		t.Fatalf("unlink: %v", err)
	}
	if fh.lastVerb.Op != "ysf_unlink" {
		t.Errorf("verb.op = %q, want ysf_unlink", fh.lastVerb.Op)
	}
}

func TestManager_EnableDisable_FlagToggle(t *testing.T) {
	fh := &fakeHelper{}
	m := &manager{helper: fh, log: slog.Default()}
	if err := m.disable(context.Background()); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if fh.lastFlag.Kind != helperclient.FlagModePaused {
		t.Errorf("flag.kind = %q", fh.lastFlag.Kind)
	}
	if !fh.lastVal {
		t.Errorf("disable should set value=true (flag present)")
	}
	if err := m.enable(context.Background()); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if fh.lastVal {
		t.Errorf("enable should set value=false (flag absent)")
	}
}

func TestManager_RemoteCommandPortFromINI(t *testing.T) {
	fh := &fakeHelper{}
	src := &fakeINISource{data: map[string][]byte{
		"ysfgateway": []byte("[Remote Commands]\nPort=6070\n"),
	}}
	m := &manager{helper: fh, iniSource: src, log: slog.Default()}
	_ = m.linkYSF(context.Background(), "31672")
	if fh.lastPort != 6070 {
		t.Errorf("port = %d, want 6070 from INI", fh.lastPort)
	}
}

func TestHandlers_APILink_InvalidBody(t *testing.T) {
	fh := &fakeHelper{}
	deps := newTestDeps(t, fh)
	h := newTestHandlers(t, fh, deps)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/ysf/link",
		strings.NewReader(`{"type":"ysf","id":"abc"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.apiLink(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	e, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("missing error envelope: %s", rec.Body.String())
	}
	if e["code"] != "invalid_reflector" {
		t.Errorf("code = %v, want invalid_reflector", e["code"])
	}
}

func TestHandlers_APILink_UnknownType(t *testing.T) {
	fh := &fakeHelper{}
	deps := newTestDeps(t, fh)
	h := newTestHandlers(t, fh, deps)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/ysf/link",
		strings.NewReader(`{"type":"xlx","id":"12345"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.apiLink(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandlers_APILink_FormBody_OK(t *testing.T) {
	fh := &fakeHelper{}
	deps := newTestDeps(t, fh)
	h := newTestHandlers(t, fh, deps)

	form := strings.NewReader("type=fcs&id=00290")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/ysf/link", form)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.apiLink(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if fh.lastVerb.Op != "ysf_link_fcs" {
		t.Errorf("verb.op = %q", fh.lastVerb.Op)
	}
}

func TestHandlers_APIUnlink_OK(t *testing.T) {
	fh := &fakeHelper{}
	deps := newTestDeps(t, fh)
	h := newTestHandlers(t, fh, deps)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/ysf/unlink", nil)
	rec := httptest.NewRecorder()
	h.apiUnlink(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if fh.lastVerb.Op != "ysf_unlink" {
		t.Errorf("verb.op = %q", fh.lastVerb.Op)
	}
}

func TestHandlers_APIEnableDisable_OK(t *testing.T) {
	fh := &fakeHelper{}
	deps := newTestDeps(t, fh)
	h := newTestHandlers(t, fh, deps)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/ysf/disable", nil)
	rec := httptest.NewRecorder()
	h.apiDisable(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("disable status = %d", rec.Code)
	}
	if !fh.lastVal {
		t.Errorf("disable should set flag value=true")
	}

	rec2 := httptest.NewRecorder()
	h.apiEnable(rec2, httptest.NewRequest(http.MethodPost, "/api/v1/modes/ysf/enable", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("enable status = %d", rec2.Code)
	}
	if fh.lastVal {
		t.Errorf("enable should set flag value=false")
	}
}

func TestHandlers_APILink_HelperError_Is502(t *testing.T) {
	fh := &fakeHelper{err: errors.New("boom")}
	deps := newTestDeps(t, fh)
	h := newTestHandlers(t, fh, deps)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/ysf/link",
		strings.NewReader(`{"type":"ysf","id":"31672"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.apiLink(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", rec.Code)
	}
}

func TestHandlers_PageRenders(t *testing.T) {
	fh := &fakeHelper{}
	deps := newTestDeps(t, fh)
	h := newTestHandlers(t, fh, deps)

	req := httptest.NewRequest(http.MethodGet, "/modes/ysf", nil)
	rec := httptest.NewRecorder()
	h.page(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "System Fusion") {
		t.Errorf("body missing title: %s", rec.Body.String())
	}
}

// recordingPublisher is a publisher for parseAndPublish tests.
type recordingPublisher struct {
	mu     sync.Mutex
	events []recordedEvent
	seq    atomic.Int64
}

type recordedEvent struct {
	Name string
	Data any
}

func (r *recordingPublisher) Publish(name string, data any) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, recordedEvent{Name: name, Data: data})
	return r.seq.Add(1)
}

func TestParseAndPublish_LinkedToReflector(t *testing.T) {
	p := &recordingPublisher{}
	parseAndPublish("M: 2022-01-02 13:30:04.841 Linked to FCS002-90", p)
	if len(p.events) != 1 || p.events[0].Name != "ysf.link" {
		t.Fatalf("events = %+v", p.events)
	}
	data := p.events[0].Data.(map[string]any)
	if data["target"] != "FCS002-90" {
		t.Errorf("target = %v", data["target"])
	}
}

func TestParseAndPublish_SkipsLinkedToMMDVM(t *testing.T) {
	p := &recordingPublisher{}
	parseAndPublish("M: 2022-01-02 13:30:04.841 Linked to MMDVM", p)
	if len(p.events) != 0 {
		t.Errorf("expected to skip modem link, got %+v", p.events)
	}
}

func TestParseAndPublish_UnlinkedFires(t *testing.T) {
	p := &recordingPublisher{}
	parseAndPublish("M: 2022-01-02 13:45:00.000 Unlinked from FCS002-90", p)
	if len(p.events) != 1 || p.events[0].Name != "ysf.unlink" {
		t.Fatalf("events = %+v", p.events)
	}
}

func TestRegister_MountsRoutes(t *testing.T) {
	mux := http.NewServeMux()
	rend, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	deps := modes.Deps{
		Renderer:  rend,
		SSE:       sse.NewHub(slog.Default()),
		Log:       slog.Default(),
		CSRFToken: "test",
	}
	if err := Register(mux, deps); err != nil {
		t.Fatalf("Register: %v", err)
	}
	// Smoke-check one of the registered routes responds (not 404).
	req := httptest.NewRequest(http.MethodGet, "/modes/ysf", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code == http.StatusNotFound {
		t.Errorf("/modes/ysf returned 404 — route not mounted")
	}
}
