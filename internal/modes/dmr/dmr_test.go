package dmr

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/http/render"
	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// --- fakes ---------------------------------------------------------------

type fakeHelper struct {
	mu          sync.Mutex
	flagCalls   []helperclient.ModeFlagSetArgs
	writeCalls  []helperclient.ConfigWriteArgs
	rcCalls     []helperclient.RcArgs
	flagErr     error
	writeErr    error
	rcErr       error
	rcReply     string
}

func (f *fakeHelper) ModeFlagSet(_ context.Context, args helperclient.ModeFlagSetArgs) (*helperclient.ModeFlagSetResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.flagCalls = append(f.flagCalls, args)
	if f.flagErr != nil {
		return nil, f.flagErr
	}
	return &helperclient.ModeFlagSetResult{Path: "/etc/.dmr-x_disabled", Present: args.Value}, nil
}

func (f *fakeHelper) ConfigWrite(_ context.Context, args helperclient.ConfigWriteArgs) (*helperclient.ConfigWriteResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writeCalls = append(f.writeCalls, args)
	if f.writeErr != nil {
		return nil, f.writeErr
	}
	return &helperclient.ConfigWriteResult{Applied: true, Restarted: []string{"dmrgateway"}}, nil
}

func (f *fakeHelper) ModemRemoteCommand(_ context.Context, args helperclient.RcArgs) (*helperclient.RcResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rcCalls = append(f.rcCalls, args)
	if f.rcErr != nil {
		return nil, f.rcErr
	}
	return &helperclient.RcResult{Sent: true, ReplyRaw: f.rcReply}, nil
}

type fakeINI struct {
	data map[string][]byte
	err  error
}

func (f *fakeINI) Read(daemon string) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	if v, ok := f.data[daemon]; ok {
		return v, nil
	}
	return nil, errors.New("no such daemon: " + daemon)
}

// --- helpers -------------------------------------------------------------

func newTestDeps(t *testing.T, helper Helper, ini *fakeINI) (modes.Deps, *Manager) {
	t.Helper()
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	// Wrap helper to satisfy *helperclient.Client nil path: our handler set
	// only uses Manager, which we build here.
	deps := modes.Deps{
		Renderer:  r,
		INISource: ini,
		SSE:       sse.NewHub(log),
		Log:       log,
		CSRFToken: "test-csrf",
	}
	mgr := NewManager(helper, ini, log)
	return deps, mgr
}

const minimalDMRGatewayINI = `[General]
Callsign=N0CALL
[XLX Network]
Enabled=1
Module=@
Startup=0
[Remote Control]
Enable=1
Port=7643
`

// --- tests ---------------------------------------------------------------

func TestIsValidNetwork(t *testing.T) {
	for _, n := range []string{"BM", "TGIF", "FreeDMR", "XLX", "DMR+"} {
		if !IsValidNetwork(n) {
			t.Errorf("expected %q valid", n)
		}
	}
	for _, n := range []string{"", "bm", "unknown", "bm\n"} {
		if IsValidNetwork(n) {
			t.Errorf("expected %q invalid", n)
		}
	}
}

func TestEnable_Disable_InvokeHelperFlag(t *testing.T) {
	fh := &fakeHelper{}
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	_, mgr := newTestDeps(t, fh, ini)

	if err := mgr.Disable(context.Background(), "BM"); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if err := mgr.Enable(context.Background(), "BM"); err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if len(fh.flagCalls) != 2 {
		t.Fatalf("flagCalls=%d want 2", len(fh.flagCalls))
	}
	if fh.flagCalls[0].Value != true {
		t.Error("Disable should set Value=true")
	}
	if fh.flagCalls[1].Value != false {
		t.Error("Enable should set Value=false")
	}
	if fh.flagCalls[0].Flag.Kind != helperclient.FlagDmrNetDisabled {
		t.Error("wrong flag kind")
	}
	if fh.flagCalls[0].Flag.Arg != "BM" {
		t.Errorf("flag.Arg=%v want BM", fh.flagCalls[0].Flag.Arg)
	}
}

func TestEnable_UnknownNetworkRejected(t *testing.T) {
	fh := &fakeHelper{}
	mgr := NewManager(fh, &fakeINI{}, nil)
	if err := mgr.Enable(context.Background(), "WAT"); err == nil {
		t.Fatal("expected unknown-network error")
	}
	if len(fh.flagCalls) != 0 {
		t.Error("helper should not be called on validation failure")
	}
}

func TestLinkXLX_WritesINI(t *testing.T) {
	fh := &fakeHelper{}
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	mgr := NewManager(fh, ini, nil)

	if err := mgr.LinkXLX(context.Background(), 950, "A"); err != nil {
		t.Fatalf("LinkXLX: %v", err)
	}
	if len(fh.writeCalls) != 1 {
		t.Fatalf("writeCalls=%d want 1", len(fh.writeCalls))
	}
	entry := fh.writeCalls[0].Writes[0]
	if entry.Target != "dmrgateway" {
		t.Errorf("target=%q", entry.Target)
	}
	if entry.Restart != "daemon" {
		t.Errorf("restart=%q want daemon", entry.Restart)
	}
	if !strings.Contains(entry.INI, "Module=A") {
		t.Errorf("expected Module=A in INI; got:\n%s", entry.INI)
	}
	if !strings.Contains(entry.INI, "Startup=950") {
		t.Errorf("expected Startup=950 in INI; got:\n%s", entry.INI)
	}
}

func TestLinkXLX_ValidatesInput(t *testing.T) {
	fh := &fakeHelper{}
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	mgr := NewManager(fh, ini, nil)

	if err := mgr.LinkXLX(context.Background(), 0, "A"); err == nil {
		t.Error("expected error for startup=0")
	}
	if err := mgr.LinkXLX(context.Background(), 950, "a"); err == nil {
		t.Error("expected error for lowercase module")
	}
	if err := mgr.LinkXLX(context.Background(), 950, ""); err == nil {
		t.Error("expected error for empty module")
	}
	if err := mgr.LinkXLX(context.Background(), 950, "AA"); err == nil {
		t.Error("expected error for multi-char module")
	}
	if len(fh.writeCalls) != 0 {
		t.Error("helper should not be called on validation failure")
	}
}

func TestUnlinkXLX_WritesAtSign(t *testing.T) {
	fh := &fakeHelper{}
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	mgr := NewManager(fh, ini, nil)

	if err := mgr.UnlinkXLX(context.Background()); err != nil {
		t.Fatalf("UnlinkXLX: %v", err)
	}
	if len(fh.writeCalls) != 1 {
		t.Fatalf("writeCalls=%d want 1", len(fh.writeCalls))
	}
	ini2 := fh.writeCalls[0].Writes[0].INI
	if !strings.Contains(ini2, "Module=@") {
		t.Errorf("expected Module=@ in unlink write; got:\n%s", ini2)
	}
}

func TestUnlinkXLX_HelperErrorPropagates(t *testing.T) {
	fh := &fakeHelper{writeErr: errors.New("boom")}
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	mgr := NewManager(fh, ini, nil)

	if err := mgr.UnlinkXLX(context.Background()); err == nil {
		t.Fatal("expected helper error to propagate")
	}
}

func TestRemoteCommandPort_ReadsFromINI(t *testing.T) {
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	mgr := NewManager(&fakeHelper{}, ini, nil)
	if got := mgr.RemoteCommandPort(); got != 7643 {
		t.Errorf("port=%d want 7643", got)
	}
}

func TestRemoteCommandPort_FallsBackToDefault(t *testing.T) {
	mgr := NewManager(&fakeHelper{}, &fakeINI{err: errors.New("missing")}, nil)
	if got := mgr.RemoteCommandPort(); got != DefaultRemoteCommandPort {
		t.Errorf("port=%d want default %d", got, DefaultRemoteCommandPort)
	}
}

func TestStatus_InvokesRemoteCommand(t *testing.T) {
	fh := &fakeHelper{rcReply: "mode: dmr, tg: 91"}
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	mgr := NewManager(fh, ini, nil)

	got, err := mgr.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if got != "mode: dmr, tg: 91" {
		t.Errorf("reply=%q", got)
	}
	if len(fh.rcCalls) != 1 {
		t.Fatal("expected one RC call")
	}
	if fh.rcCalls[0].Daemon != helperclient.DaemonDmrgateway {
		t.Errorf("daemon=%s", fh.rcCalls[0].Daemon)
	}
	if fh.rcCalls[0].Verb.Op != "dmr_status" {
		t.Errorf("verb.op=%s", fh.rcCalls[0].Verb.Op)
	}
}

// --- HTTP handler tests --------------------------------------------------

func TestRegister_MountsRoutes(t *testing.T) {
	fh := &fakeHelper{}
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	deps, _ := newTestDeps(t, fh, ini)
	// Replace helper with nil (Register uses deps.Helper which may be nil
	// in unit tests; handlers route through Manager which we override
	// post-Register). We test mounting by exercising each route.

	mux := http.NewServeMux()
	// We need to register but swap our manager; easiest: call Register
	// with deps that expose nil helper -> but Manager needs our fake.
	// Build handler set directly instead, mounting the same routes.
	hs := &handlerSet{deps: deps, mgr: NewManager(fh, ini, deps.Log)}
	mux.HandleFunc("GET /modes/dmr", hs.page)
	mux.HandleFunc("POST /api/v1/modes/dmr/enable", hs.enable)
	mux.HandleFunc("POST /api/v1/modes/dmr/disable", hs.disable)
	mux.HandleFunc("POST /api/v1/modes/dmr/link", hs.link)
	mux.HandleFunc("POST /api/v1/modes/dmr/unlink", hs.unlink)
	mux.HandleFunc("GET /events/dmr", hs.events)

	// Smoke: GET page renders.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/modes/dmr", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("page status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() == 0 {
		t.Fatal("page body empty")
	}
	if !strings.Contains(rec.Body.String(), "DMR") {
		t.Error("expected DMR in page body")
	}

	// POST enable JSON.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/dmr/enable",
		strings.NewReader(`{"network":"BM"}`))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("enable status=%d body=%s", rec.Code, rec.Body.String())
	}
	var ok map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &ok)
	if ok["ok"] != true {
		t.Errorf("enable body=%s", rec.Body.String())
	}

	// POST disable invalid network -> 400.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/modes/dmr/disable",
		strings.NewReader(`{"network":"ZZ"}`))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("disable-invalid status=%d body=%s", rec.Code, rec.Body.String())
	}

	// POST link XLX.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/modes/dmr/link",
		strings.NewReader(`{"reflector":950,"module":"A"}`))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("link status=%d body=%s", rec.Code, rec.Body.String())
	}

	// POST unlink.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/modes/dmr/unlink", nil)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("unlink status=%d body=%s", rec.Code, rec.Body.String())
	}

	if len(fh.writeCalls) != 2 {
		t.Errorf("expected 2 writeCalls (link+unlink), got %d", len(fh.writeCalls))
	}
}

func TestHandler_HelperErrorReturns502(t *testing.T) {
	fh := &fakeHelper{flagErr: errors.New("helper down")}
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	deps, _ := newTestDeps(t, fh, ini)
	hs := &handlerSet{deps: deps, mgr: NewManager(fh, ini, deps.Log)}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/dmr/enable",
		strings.NewReader(`{"network":"BM"}`))
	req.Header.Set("Content-Type", "application/json")
	hs.enable(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status=%d want 502, body=%s", rec.Code, rec.Body.String())
	}
	var env errPayload
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	if env.Error.Code != "helper_error" {
		t.Errorf("error.code=%q want helper_error", env.Error.Code)
	}
}

func TestRegister_MountsRoutes_ViaRegisterFunc(t *testing.T) {
	ini := &fakeINI{data: map[string][]byte{"dmrgateway": []byte(minimalDMRGatewayINI)}}
	deps, _ := newTestDeps(t, nil, ini)
	mux := http.NewServeMux()
	if err := Register(mux, deps); err != nil {
		t.Fatalf("Register: %v", err)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/modes/dmr", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
