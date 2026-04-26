package pocsag

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
)

type fakeHelper struct {
	calls []helperclient.ModeFlagSetArgs
	err   error
}

func (f *fakeHelper) ModeFlagSet(_ context.Context, args helperclient.ModeFlagSetArgs) (*helperclient.ModeFlagSetResult, error) {
	f.calls = append(f.calls, args)
	if f.err != nil {
		return nil, f.err
	}
	return &helperclient.ModeFlagSetResult{Path: "/etc/pocsag_paused", Present: args.Value}, nil
}

func newMux(t *testing.T, helper HelperClient) *http.ServeMux {
	t.Helper()
	mux := http.NewServeMux()
	mgr := NewManager(helper)
	mux.Handle("POST /api/v1/modes/pocsag/enable", enableHandler(mgr, modes.Deps{}))
	mux.Handle("POST /api/v1/modes/pocsag/disable", disableHandler(mgr, modes.Deps{}))
	mux.Handle("POST /api/v1/modes/pocsag/link", linkUnsupportedHandler())
	mux.Handle("POST /api/v1/modes/pocsag/unlink", linkUnsupportedHandler())
	return mux
}

func TestEnable_InvokesModePausedFalse(t *testing.T) {
	h := &fakeHelper{}
	mux := newMux(t, h)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/pocsag/enable", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"ok":true}` {
		t.Fatalf("body = %q", got)
	}
	if len(h.calls) != 1 {
		t.Fatalf("helper calls = %d, want 1", len(h.calls))
	}
	got := h.calls[0]
	if got.Flag.Kind != helperclient.FlagModePaused {
		t.Fatalf("flag kind = %q, want mode_paused", got.Flag.Kind)
	}
	if got.Value != false {
		t.Fatalf("value = %v, want false", got.Value)
	}
	if slug, ok := got.Flag.Arg.(helperclient.ModeSlug); !ok || slug != modeSlug {
		t.Fatalf("flag arg = %v, want pocsag slug", got.Flag.Arg)
	}
}

func TestDisable_InvokesModePausedTrue(t *testing.T) {
	h := &fakeHelper{}
	mux := newMux(t, h)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/pocsag/disable", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if len(h.calls) != 1 || h.calls[0].Value != true {
		t.Fatalf("helper calls = %+v", h.calls)
	}
}

func TestEnable_HelperError_Returns502(t *testing.T) {
	h := &fakeHelper{err: errors.New("socket closed")}
	mux := newMux(t, h)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/pocsag/enable", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if _, ok := body["error"]; !ok {
		t.Fatalf("body missing error key: %v", body)
	}
}

func TestLink_ReturnsUnsupported(t *testing.T) {
	mux := newMux(t, &fakeHelper{})

	for _, path := range []string{"/api/v1/modes/pocsag/link", "/api/v1/modes/pocsag/unlink"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotImplemented {
			t.Fatalf("%s: status = %d, want 501; body=%s", path, rec.Code, rec.Body.String())
		}
		var body struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: decode body: %v", path, err)
		}
		if body.Error.Code != "unsupported" {
			t.Fatalf("%s: error.code = %q, want unsupported", path, body.Error.Code)
		}
		if !strings.Contains(body.Error.Message, "push-only") {
			t.Fatalf("%s: error.message = %q, want to mention push-only", path, body.Error.Message)
		}
	}
}

func TestParseLine_DAPNETGateway(t *testing.T) {
	// Sample DAPNETGateway line — order per legacy pocsag-live-data.php:
	// fields[0]=date, [1]=time.ms, [6]=slot, [8]=ric (with trailing comma).
	// Indices:         0          1           2  3 4 5 6 7   8
	line := `2026-04-19 12:34:56.789 M: tok a b 1 x 1234567, "Hello DAPNET"`

	msg := parseLine(line)
	if msg == nil {
		t.Fatalf("parseLine returned nil for valid line")
	}
	if msg.Slot != "1" {
		t.Errorf("slot = %q, want 1", msg.Slot)
	}
	if msg.RIC != "1234567" {
		t.Errorf("ric = %q, want 1234567", msg.RIC)
	}
	if msg.Text != "Hello DAPNET" {
		t.Errorf("text = %q, want Hello DAPNET", msg.Text)
	}
	if !strings.HasPrefix(msg.TimeUTC, "2026-04-19T12:34:56") {
		t.Errorf("time = %q, want 2026-04-19T12:34:56... prefix", msg.TimeUTC)
	}
}

func TestParseLine_NonMessageIgnored(t *testing.T) {
	cases := []string{
		"",
		"2026-04-19 12:34:56.789 M: startup line without a quoted body",
		"not a log line at all",
	}
	for _, c := range cases {
		if got := parseLine(c); got != nil {
			t.Errorf("parseLine(%q) = %+v, want nil", c, got)
		}
	}
}

func TestSanitizeText_StripsControlChars(t *testing.T) {
	got := sanitizeText("hi\x01\x02there\x7f")
	if got != "hithere" {
		t.Errorf("sanitizeText = %q, want hithere", got)
	}
}
