package m17

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/modes"
)

// fakeINI satisfies handlers.INISource for tests.
type fakeINI struct {
	data map[string][]byte
	err  error
}

func (f fakeINI) Read(daemon string) ([]byte, error) {
	if f.err != nil {
		return nil, f.err
	}
	if b, ok := f.data[daemon]; ok {
		return b, nil
	}
	return nil, errors.New("not found")
}

func TestValidateTarget(t *testing.T) {
	cases := []struct {
		in   string
		ok   bool
		want string
	}{
		{"M17-USA", true, "M17-USA"},
		{"  M17-USA\t", true, "M17-USA"},
		{"AB_12", true, "AB_12"},
		{"", false, ""},
		{"   ", false, ""},
		{"bad!target", false, ""},
		{"with space", false, ""},
		{strings.Repeat("A", 33), false, ""},
		{strings.Repeat("A", 32), true, strings.Repeat("A", 32)},
	}
	for _, tc := range cases {
		got, err := validateTarget(tc.in)
		if tc.ok && err != nil {
			t.Errorf("validateTarget(%q): unexpected err %v", tc.in, err)
			continue
		}
		if !tc.ok && err == nil {
			t.Errorf("validateTarget(%q): expected error, got %q", tc.in, got)
			continue
		}
		if tc.ok && got != tc.want {
			t.Errorf("validateTarget(%q): got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestResolvePortHappy(t *testing.T) {
	ini := fakeINI{data: map[string][]byte{
		"m17gateway": []byte("[Remote Commands]\nPort=7658\n"),
	}}
	mgr := newManager(modes.Deps{INISource: ini})
	p, err := mgr.resolvePort()
	if err != nil {
		t.Fatalf("resolvePort: %v", err)
	}
	if p != 7658 {
		t.Fatalf("port: got %d want 7658", p)
	}
}

func TestResolvePortMissingPortKey(t *testing.T) {
	ini := fakeINI{data: map[string][]byte{
		"m17gateway": []byte("[General]\nCallsign=N0CALL\n"),
	}}
	mgr := newManager(modes.Deps{INISource: ini})
	_, err := mgr.resolvePort()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !isPortUnresolved(err) {
		t.Fatalf("expected isPortUnresolved, got %v", err)
	}
}

func TestResolvePortInvalid(t *testing.T) {
	ini := fakeINI{data: map[string][]byte{
		"m17gateway": []byte("[Remote Commands]\nPort=0\n"),
	}}
	mgr := newManager(modes.Deps{INISource: ini})
	_, err := mgr.resolvePort()
	if err == nil || !isPortUnresolved(err) {
		t.Fatalf("expected invalid-port classified error, got %v", err)
	}
}

func TestResolvePortNoINISource(t *testing.T) {
	mgr := newManager(modes.Deps{})
	_, err := mgr.resolvePort()
	if err == nil || !isPortUnresolved(err) {
		t.Fatalf("expected unresolved error, got %v", err)
	}
}

func TestApiLinkBadJSON(t *testing.T) {
	mgr := newManager(modes.Deps{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/m17/link",
		bytes.NewBufferString("{ not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mgr.apiLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d want 400", w.Code)
	}
}

func TestApiLinkInvalidTarget(t *testing.T) {
	mgr := newManager(modes.Deps{})
	form := url.Values{}
	form.Set("target", "not good")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/m17/link",
		strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mgr.apiLink(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d want 400", w.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["error"] == nil {
		t.Fatal("expected error field in body")
	}
}

func TestApiLinkPortUnresolvedReturns503(t *testing.T) {
	// No INISource and no helper; validateTarget passes, then callLink tries
	// to resolve the port and fails with a classified error.
	mgr := newManager(modes.Deps{})
	form := url.Values{}
	form.Set("target", "M17-USA")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/m17/link",
		strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mgr.apiLink(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status: got %d want 503", w.Code)
	}
	if !strings.Contains(w.Body.String(), "M17 RemoteCommand not configured") {
		t.Fatalf("expected configuration guidance in body, got %s", w.Body.String())
	}
}

func TestApiUnlinkPortUnresolvedReturns503(t *testing.T) {
	mgr := newManager(modes.Deps{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/m17/unlink", nil)
	w := httptest.NewRecorder()
	mgr.apiUnlink(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status: got %d want 503", w.Code)
	}
}

func TestIsPortUnresolvedClassification(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{errors.New("m17gateway INI source unavailable"), true},
		{errors.New("read m17gateway ini: boom"), true},
		{errors.New("m17gateway: [Remote Commands] Port not set"), true},
		{errors.New("m17gateway: invalid port \"abc\""), true},
		{errors.New("some other error"), false},
		{nil, false},
	}
	for _, tc := range cases {
		if got := isPortUnresolved(tc.err); got != tc.want {
			t.Errorf("isPortUnresolved(%v): got %v want %v", tc.err, got, tc.want)
		}
	}
}

func TestRegisterNilMux(t *testing.T) {
	if err := Register(nil, modes.Deps{}); err == nil {
		t.Fatal("expected error for nil mux")
	}
}

func TestRegisterNilRenderer(t *testing.T) {
	mux := http.NewServeMux()
	if err := Register(mux, modes.Deps{}); err == nil {
		t.Fatal("expected error for nil renderer")
	}
}
