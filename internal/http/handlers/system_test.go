package handlers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
	"github.com/Wibjibit/Sparq-Star/internal/sysinfo"
)

// fakeSysinfoReader is a stub for *sysinfo.Reader. It always returns
// the canned snapshot; production code reads /proc.
type fakeSysinfoReader struct {
	snap sysinfo.Snapshot
}

func (f *fakeSysinfoReader) Snapshot(_ context.Context) sysinfo.Snapshot {
	return f.snap
}

// fakeHelperSystem is a stub for the helper's SystemInfo RPC. res
// simulates a successful call, err simulates the helper being
// unreachable.
type fakeHelperSystem struct {
	res *helperclient.SystemInfoResult
	err error
}

func (f *fakeHelperSystem) SystemInfo(_ context.Context) (*helperclient.SystemInfoResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.res, nil
}

func newSystemTestHandlers(t *testing.T) *Handlers {
	t.Helper()
	h := newTestHandlers(t)
	h.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	return h
}

func canonicalSnapshot() sysinfo.Snapshot {
	return sysinfo.Snapshot{
		Hostname:      "sparq-pi",
		Kernel:        "6.6.20-v8+",
		UptimeSeconds: 123456,
		CPU:           sysinfo.CPUInfo{Load: [3]float64{0.12, 0.34, 0.56}, Count: 4},
		Memory:        sysinfo.MemoryInfo{TotalMB: 4096, AvailableMB: 3584},
		Disk: []sysinfo.Mount{
			{Mount: "/", TotalMB: 16000, UsedMB: 1500, AvailableMB: 14500},
		},
		Network: []sysinfo.InterfaceStat{
			{Name: "eth0", RxBytes: 9000, TxBytes: 4000},
		},
		Thermal: sysinfo.ThermalInfo{CPUMilliC: 48123},
	}
}

func TestAPISystemInfo_HappyPath(t *testing.T) {
	h := newSystemTestHandlers(t)
	h.Sysinfo = &fakeSysinfoReader{snap: canonicalSnapshot()}
	h.HelperSystem = &fakeHelperSystem{res: &helperclient.SystemInfoResult{
		Versions: map[string]string{"mmdvmhost": "1.4.45", "dmrgateway": "2.0.3"},
	}}

	req := httptest.NewRequest("GET", "/api/v1/system/info", nil)
	w := httptest.NewRecorder()
	h.APISystemInfo(w, req)

	resp := w.Result()
	if resp.StatusCode != 200 {
		t.Fatalf("status: got %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("content-type: got %q", ct)
	}

	var body sysinfo.Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Hostname != "sparq-pi" {
		t.Errorf("hostname: got %q, want sparq-pi", body.Hostname)
	}
	if body.CPU.Count != 4 || body.CPU.Load[0] != 0.12 {
		t.Errorf("cpu: got %+v", body.CPU)
	}
	if body.Versions["mmdvmhost"] != "1.4.45" {
		t.Errorf("versions: got %+v", body.Versions)
	}
	if body.Thermal.CPUMilliC != 48123 {
		t.Errorf("temp: got %+v", body.Thermal)
	}
}

func TestAPISystemInfo_HelperDown(t *testing.T) {
	logBuf := &bytes.Buffer{}
	h := newSystemTestHandlers(t)
	h.Log = slog.New(slog.NewTextHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	h.Sysinfo = &fakeSysinfoReader{snap: canonicalSnapshot()}
	h.HelperSystem = &fakeHelperSystem{err: errors.New("helper: dial unix: connection refused")}

	req := httptest.NewRequest("GET", "/api/v1/system/info", nil)
	w := httptest.NewRecorder()
	h.APISystemInfo(w, req)

	resp := w.Result()
	if resp.StatusCode != 200 {
		t.Fatalf("helper-down must not 500; got %d", resp.StatusCode)
	}

	// We have to parse manually because sysinfo.Snapshot has
	// `json:"versions,omitempty"` which drops an empty-but-non-nil map
	// on re-decode — we only care here that the JSON on the wire is
	// shaped correctly, not round-trip fidelity.
	raw, _ := io.ReadAll(resp.Body)
	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if generic["hostname"] != "sparq-pi" {
		t.Errorf("snapshot body must still populate; got %+v", generic)
	}
	if v, ok := generic["versions"]; ok {
		if m, isMap := v.(map[string]any); !isMap || len(m) != 0 {
			t.Errorf("versions must be empty when helper is down; got %v", v)
		}
	}
	if !strings.Contains(logBuf.String(), "helper SystemInfo unavailable") {
		t.Errorf("expected helper-down warning in log, got:\n%s", logBuf.String())
	}
}

func TestAPISystemInfo_NilSysinfoStillOK(t *testing.T) {
	h := newSystemTestHandlers(t)
	req := httptest.NewRequest("GET", "/api/v1/system/info", nil)
	w := httptest.NewRecorder()
	h.APISystemInfo(w, req)

	if w.Result().StatusCode != 200 {
		t.Fatalf("nil reader must not 500; got %d", w.Result().StatusCode)
	}
	raw, _ := io.ReadAll(w.Result().Body)
	if !strings.Contains(string(raw), `"cpu"`) {
		t.Errorf("want well-formed empty snapshot; got %s", string(raw))
	}
}

func TestSplitSnapshot_EventPayloads(t *testing.T) {
	snap := canonicalSnapshot()
	snap.Versions = map[string]string{"mmdvmhost": "1.4.45"}
	parts := splitSnapshot(snap)

	if len(parts) != 4 {
		t.Fatalf("expected 4 event payloads, got %d", len(parts))
	}

	// Order: load → temp → net → version.
	names := []string{parts[0].name, parts[1].name, parts[2].name, parts[3].name}
	wantNames := []string{SystemEventLoad, SystemEventTemp, SystemEventNet, SystemEventVersion}
	for i, w := range wantNames {
		if names[i] != w {
			t.Errorf("event %d: got %q want %q", i, names[i], w)
		}
	}

	load, ok := parts[0].data.(map[string]any)
	if !ok {
		t.Fatalf("system.load payload wrong type: %T", parts[0].data)
	}
	if load["uptime_seconds"].(int64) != 123456 {
		t.Errorf("load.uptime_seconds: got %v", load["uptime_seconds"])
	}

	temp, ok := parts[1].data.(sysinfo.ThermalInfo)
	if !ok {
		t.Fatalf("system.temp payload wrong type: %T", parts[1].data)
	}
	if temp.CPUMilliC != 48123 {
		t.Errorf("temp millic: got %d", temp.CPUMilliC)
	}

	netArr, ok := parts[2].data.([]sysinfo.InterfaceStat)
	if !ok {
		t.Fatalf("system.net payload wrong type: %T", parts[2].data)
	}
	if len(netArr) != 1 || netArr[0].Name != "eth0" {
		t.Errorf("net: %+v", netArr)
	}

	ver, ok := parts[3].data.(map[string]any)
	if !ok {
		t.Fatalf("system.version payload wrong type: %T", parts[3].data)
	}
	if ver["kernel"] != "6.6.20-v8+" || ver["hostname"] != "sparq-pi" {
		t.Errorf("version payload: %+v", ver)
	}
	vmap, ok := ver["versions"].(map[string]string)
	if !ok || vmap["mmdvmhost"] != "1.4.45" {
		t.Errorf("versions map: %+v (type %T)", ver["versions"], ver["versions"])
	}
}

// streamRecorderSys is a local streaming httptest wrapper. Mirrors the
// internal helper in internal/sse/hub_test.go so this test file does
// not reach across package boundaries.
type streamRecorderSys struct {
	*httptest.ResponseRecorder
	pw *io.PipeWriter
	mu sync.Mutex
}

func (s *streamRecorderSys) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pw.Write(p)
}

func (s *streamRecorderSys) Flush() {}

func newSystemStreamRecorder() (*streamRecorderSys, *bufio.Reader, func()) {
	pr, pw := io.Pipe()
	rec := &streamRecorderSys{
		ResponseRecorder: httptest.NewRecorder(),
		pw:               pw,
	}
	return rec, bufio.NewReader(pr), func() {
		_ = pw.Close()
		_ = pr.Close()
	}
}

func readFrameSys(t *testing.T, r *bufio.Reader, timeout time.Duration) string {
	t.Helper()
	ch := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		var b strings.Builder
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				errCh <- err
				return
			}
			b.WriteString(line)
			if line == "\n" || line == "\r\n" {
				ch <- b.String()
				return
			}
		}
	}()
	select {
	case s := <-ch:
		return s
	case err := <-errCh:
		t.Fatalf("readFrame: %v", err)
	case <-time.After(timeout):
		t.Fatalf("readFrame: timed out after %s", timeout)
	}
	return ""
}

func TestEventsSystem_EmitsAllFourEventTypes(t *testing.T) {
	hub := sse.NewHub(nil)
	h := newSystemTestHandlers(t)
	h.SSE = hub
	h.Sysinfo = &fakeSysinfoReader{snap: canonicalSnapshot()}
	h.HelperSystem = &fakeHelperSystem{res: &helperclient.SystemInfoResult{
		Versions: map[string]string{"mmdvmhost": "1.4.45"},
	}}

	rec, reader, stop := newSystemStreamRecorder()
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest("GET", "/events/system", nil).WithContext(ctx)
	done := make(chan struct{})
	go func() {
		h.EventsSystem(rec, req)
		close(done)
	}()

	want := []string{
		"event: " + SystemEventLoad,
		"event: " + SystemEventTemp,
		"event: " + SystemEventNet,
		"event: " + SystemEventVersion,
	}
	got := make([]string, 0, 4)
	for i := 0; i < 4; i++ {
		frame := readFrameSys(t, reader, 2*time.Second)
		got = append(got, frame)
	}
	cancel()
	<-done

	seen := strings.Join(got, "\n---\n")
	for _, tag := range want {
		if !strings.Contains(seen, tag) {
			t.Errorf("missing frame tag %q in:\n%s", tag, seen)
		}
	}
	if !strings.Contains(seen, `"mmdvmhost":"1.4.45"`) {
		t.Errorf("expected versions payload to include mmdvmhost 1.4.45; got:\n%s", seen)
	}
}

func TestEventsSystem_PublishesLiveFrame(t *testing.T) {
	hub := sse.NewHub(nil)
	h := newSystemTestHandlers(t)
	h.SSE = hub
	h.Sysinfo = &fakeSysinfoReader{snap: canonicalSnapshot()}

	rec, reader, stop := newSystemStreamRecorder()
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest("GET", "/events/system", nil).WithContext(ctx)
	done := make(chan struct{})
	go func() {
		h.EventsSystem(rec, req)
		close(done)
	}()

	// Drain the 4 initial snapshot frames.
	for i := 0; i < 4; i++ {
		readFrameSys(t, reader, 2*time.Second)
	}

	// Publish a live event and verify the client receives it.
	hub.Channel(SystemChannelName).Publish("system.temp", sysinfo.ThermalInfo{CPUMilliC: 65000})
	live := readFrameSys(t, reader, 2*time.Second)
	if !strings.Contains(live, "event: system.temp") {
		t.Errorf("expected live system.temp frame; got:\n%s", live)
	}
	if !strings.Contains(live, `"cpu_millic":65000`) {
		t.Errorf("expected 65000 millic payload; got:\n%s", live)
	}

	cancel()
	<-done
}

func TestEventsSystem_NoHubReturnsServiceUnavailable(t *testing.T) {
	h := newSystemTestHandlers(t)
	req := httptest.NewRequest("GET", "/events/system", nil)
	w := httptest.NewRecorder()
	h.EventsSystem(w, req)
	if w.Result().StatusCode != 503 {
		t.Errorf("want 503 when SSE is nil; got %d", w.Result().StatusCode)
	}
}
