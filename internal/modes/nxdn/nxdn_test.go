package nxdn

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/http/render"
	"github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

func TestParseHostsSkipsCommentsAndBlanks(t *testing.T) {
	data := []byte(`# leading comment
# TGID Name Host Port
10     Parrot  parrot.example 41400
31672  USA     us.example     41400

# mid comment
65519  EdgeTG  edge.example   41400
notanumber X Y
`)
	hosts := parseHostsBytes(data)
	if len(hosts) != 3 {
		t.Fatalf("want 3 hosts, got %d (%+v)", len(hosts), hosts)
	}
	if hosts[0].TGID != 10 || hosts[0].Name != "Parrot" {
		t.Errorf("parsed[0]=%+v", hosts[0])
	}
	if hosts[1].TGID != 31672 || hosts[1].Name != "USA" {
		t.Errorf("parsed[1]=%+v", hosts[1])
	}
	if hosts[2].TGID != 65519 {
		t.Errorf("parsed[2]=%+v", hosts[2])
	}
}

func TestValidateTalkGroup(t *testing.T) {
	cases := []struct {
		tg      uint32
		wantErr bool
	}{
		{0, true},
		{1, false},
		{9999, false}, // allowed by range; unlink uses dedicated verb
		{65519, false},
		{65520, true},
	}
	for _, c := range cases {
		err := validateTalkGroup(c.tg)
		if (err != nil) != c.wantErr {
			t.Errorf("validateTalkGroup(%d) err=%v wantErr=%v", c.tg, err, c.wantErr)
		}
	}
}

func TestRegisterMountsRoutes(t *testing.T) {
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	mux := http.NewServeMux()
	deps := modes.Deps{
		Renderer: r,
		SSE:      sse.NewHub(nil),
	}
	if err := Register(mux, deps); err != nil {
		t.Fatalf("Register: %v", err)
	}
	for _, path := range []string{
		"/modes/nxdn",
		"/api/v1/modes/nxdn/enable",
		"/api/v1/modes/nxdn/disable",
		"/api/v1/modes/nxdn/link",
		"/api/v1/modes/nxdn/unlink",
		"/events/nxdn",
	} {
		method := http.MethodPost
		if path == "/modes/nxdn" || path == "/events/nxdn" {
			method = http.MethodGet
		}
		req := httptest.NewRequest(method, path, nil)
		_, pat := mux.Handler(req)
		if pat == "" {
			t.Errorf("route %q %s not mounted", method, path)
		}
	}
}

func TestPageRendersWithoutHelper(t *testing.T) {
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	mux := http.NewServeMux()
	deps := modes.Deps{Renderer: r, SSE: sse.NewHub(nil), CSRFToken: "test-token"}
	if err := Register(mux, deps); err != nil {
		t.Fatalf("Register: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/modes/nxdn", nil)
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "NXDN") {
		t.Errorf("body missing NXDN heading: %s", body)
	}
	if !strings.Contains(body, "/api/v1/modes/nxdn/link") {
		t.Errorf("body missing link action")
	}
}

func TestApiLinkRejectsOutOfRange(t *testing.T) {
	m := &Manager{deps: modes.Deps{}, port: defaultRemoteCommandPort}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/nxdn/link",
		strings.NewReader(`{"talkgroup":70000}`))
	req.Header.Set("Content-Type", "application/json")
	m.apiLink(rec, req)
	if rec.Code != http.StatusBadGateway && rec.Code != http.StatusBadRequest {
		t.Errorf("expected error status, got %d", rec.Code)
	}
}

func TestApiLinkRejectsNoHelper(t *testing.T) {
	m := &Manager{deps: modes.Deps{}, port: defaultRemoteCommandPort}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/modes/nxdn/link",
		strings.NewReader(`{"talkgroup":31672}`))
	req.Header.Set("Content-Type", "application/json")
	m.apiLink(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Errorf("want 502, got %d body=%s", rec.Code, rec.Body.String())
	}
}
