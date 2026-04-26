package p25

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/http/render"
	"github.com/Wibjibit/Sparq-Star/internal/modes"
	"os"
)

func TestValidateTG(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		tg   uint32
		ok   bool
	}{
		{"zero", 0, false},
		{"min", 1, true},
		{"typical", 31672, true},
		{"unlink", 9999, true},
		{"max", 16777215, true},
		{"overflow", 16777216, false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateTG(tc.tg)
			gotOK := err == nil
			if gotOK != tc.ok {
				t.Fatalf("ValidateTG(%d): ok=%v err=%v", tc.tg, gotOK, err)
			}
		})
	}
}

func TestParseTG(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want uint32
		ok   bool
	}{
		{"31672", 31672, true},
		{"  42  ", 42, true},
		{"", 0, false},
		{"abc", 0, false},
		{"0", 0, false},
		{"99999999", 0, false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			got, err := ParseTG(tc.in)
			if (err == nil) != tc.ok {
				t.Fatalf("ParseTG(%q): ok=%v err=%v", tc.in, err == nil, err)
			}
			if tc.ok && got != tc.want {
				t.Fatalf("ParseTG(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseP25Hosts(t *testing.T) {
	t.Parallel()
	// Format per P25Hosts.txt convention: whitespace-delimited
	// <id> <name> <address> <port> [extra cols]. Comments + blanks skipped.
	in := `# P25 reflectors — comment line
10100   America-TAC310         p25.wpsd.rocks      41000
10200   USA-P25-Nationwide     p25a.example.com    41000    extra-column
# another comment
1       TG-One                 1.2.3.4             41000

31672   MI5-P25                reflector.local     41000
`
	got := ParseP25Hosts(in)
	if len(got) != 4 {
		t.Fatalf("ParseP25Hosts: got %d rows, want 4; rows=%v", len(got), got)
	}
	if got[0].ID != "10100" || got[0].Name != "America-TAC310" || got[0].Address != "p25.wpsd.rocks" || got[0].Port != "41000" {
		t.Errorf("row0 = %+v", got[0])
	}
	if got[1].ID != "10200" || got[1].Address != "p25a.example.com" {
		t.Errorf("row1 = %+v", got[1])
	}
	if got[3].ID != "31672" || got[3].Name != "MI5-P25" {
		t.Errorf("row3 = %+v", got[3])
	}
}

func TestRegister_MountsRoutes(t *testing.T) {
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	mux := http.NewServeMux()
	deps := modes.Deps{
		Renderer:  r,
		CSRFToken: "csrf-test",
	}
	if err := Register(mux, deps); err != nil {
		t.Fatalf("Register: %v", err)
	}

	for _, tc := range []struct {
		method, path string
		wantHandler  bool
	}{
		{"GET", "/modes/p25", true},
		{"POST", "/api/v1/modes/p25/enable", true},
		{"POST", "/api/v1/modes/p25/disable", true},
		{"POST", "/api/v1/modes/p25/link", true},
		{"POST", "/api/v1/modes/p25/unlink", true},
		{"GET", "/events/p25", true},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		h, pattern := mux.Handler(req)
		if pattern == "" && tc.wantHandler {
			t.Errorf("no handler for %s %s", tc.method, tc.path)
		}
		if h == nil {
			t.Errorf("nil handler for %s %s", tc.method, tc.path)
		}
	}
}

func TestRegister_NilMux(t *testing.T) {
	if err := Register(nil, modes.Deps{}); err == nil {
		t.Fatal("Register(nil mux): want error")
	}
}

func TestRegister_NilRenderer(t *testing.T) {
	if err := Register(http.NewServeMux(), modes.Deps{}); err == nil {
		t.Fatal("Register(no renderer): want error")
	}
}

func TestPage_RendersWithNoHosts(t *testing.T) {
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	dir := t.TempDir()
	mux := http.NewServeMux()
	deps := modes.Deps{
		Renderer:     r,
		CSRFToken:    "csrf-test",
		HostlistsDir: dir,
	}
	if err := Register(mux, deps); err != nil {
		t.Fatalf("Register: %v", err)
	}
	req := httptest.NewRequest("GET", "/modes/p25", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	if !strings.Contains(body, "No P25 reflectors available") {
		t.Errorf("empty-state text missing. body=%s", body)
	}
	if !strings.Contains(body, "csrf-test") {
		t.Errorf("CSRF meta token missing")
	}
}

func TestPage_RendersHostsTable(t *testing.T) {
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	dir := t.TempDir()
	hosts := "10100 America-TAC310 p25.example.com 41000\n10200 USA-P25 p25a.example.com 41000\n"
	if err := os.WriteFile(filepath.Join(dir, "P25Hosts.txt"), []byte(hosts), 0o644); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	deps := modes.Deps{
		Renderer:     r,
		CSRFToken:    "csrf-test",
		HostlistsDir: dir,
	}
	if err := Register(mux, deps); err != nil {
		t.Fatalf("Register: %v", err)
	}
	req := httptest.NewRequest("GET", "/modes/p25", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rr.Code, rr.Body.String())
	}
	body := rr.Body.String()
	for _, want := range []string{"America-TAC310", "USA-P25", "10100", "p25.example.com"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestAPILink_InvalidTG(t *testing.T) {
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	mux := http.NewServeMux()
	if err := Register(mux, modes.Deps{Renderer: r}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	req := httptest.NewRequest("POST", "/api/v1/modes/p25/link", strings.NewReader("tg=bogus"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body=%s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "error") {
		t.Errorf("expected error payload, got %s", rr.Body.String())
	}
}

func TestAPILink_NoHelper(t *testing.T) {
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	mux := http.NewServeMux()
	if err := Register(mux, modes.Deps{Renderer: r}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	req := httptest.NewRequest("POST", "/api/v1/modes/p25/link", strings.NewReader("tg=31672"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, body=%s", rr.Code, rr.Body.String())
	}
}

func TestAPIUnlink_NoHelper(t *testing.T) {
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	mux := http.NewServeMux()
	if err := Register(mux, modes.Deps{Renderer: r}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	req := httptest.NewRequest("POST", "/api/v1/modes/p25/unlink", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, body=%s", rr.Code, rr.Body.String())
	}
}

type stubINI struct {
	data map[string][]byte
}

func (s stubINI) Read(daemon string) ([]byte, error) {
	raw, ok := s.data[daemon]
	if !ok {
		return nil, os.ErrNotExist
	}
	return raw, nil
}

func TestManager_RemotePort_Default(t *testing.T) {
	m := NewManager(modes.Deps{})
	if got := m.RemotePort(); got != defaultP25RemotePort {
		t.Errorf("RemotePort default = %d, want %d", got, defaultP25RemotePort)
	}
}

func TestManager_RemotePort_FromINI(t *testing.T) {
	ini := []byte("[Remote Commands]\nPort=7074\n")
	m := NewManager(modes.Deps{INISource: stubINI{data: map[string][]byte{"p25gateway": ini}}})
	if got := m.RemotePort(); got != 7074 {
		t.Errorf("RemotePort = %d, want 7074", got)
	}
}

func TestManager_RemotePort_INIMissingKey_FallsBack(t *testing.T) {
	ini := []byte("[Remote Commands]\nEnable=1\n")
	m := NewManager(modes.Deps{INISource: stubINI{data: map[string][]byte{"p25gateway": ini}}})
	if got := m.RemotePort(); got != defaultP25RemotePort {
		t.Errorf("RemotePort fallback = %d, want %d", got, defaultP25RemotePort)
	}
}
