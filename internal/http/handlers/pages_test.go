package handlers

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/http/render"
)

func newTestHandlers(t *testing.T) *Handlers {
	t.Helper()
	r, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	return New(r, helperclient.New(""), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

// routeTable matches app.registerRoutes so the test suite catches any
// route that was added but forgot a handler binding.
type routeCase struct {
	method      string
	path        string
	pattern     string
	handler     func(h *Handlers) http.HandlerFunc
	wantStatus  int
	wantContent string
	wantBody    string
}

func TestPageHandlers(t *testing.T) {
	h := newTestHandlers(t)

	cases := []routeCase{
		{"GET", "/", "/{$}", func(h *Handlers) http.HandlerFunc { return h.Dashboard }, 200, "text/html; charset=utf-8", "Dashboard"},
		{"GET", "/modes", "/modes", func(h *Handlers) http.HandlerFunc { return h.ModesIndex }, 200, "text/html; charset=utf-8", "Modes"},
		// Per-mode /modes/{slug} routes now live in internal/modes/{slug};
		// each mode's own _test.go (TestRegister_MountsRoutes) covers them.
		{"GET", "/config", "/config", func(h *Handlers) http.HandlerFunc { return h.ConfigIndex }, 200, "text/html; charset=utf-8", "Configuration"},
		{"GET", "/config/mmdvmhost", "/config/{daemon}", func(h *Handlers) http.HandlerFunc { return h.ConfigEditor }, 200, "text/html; charset=utf-8", "mmdvmhost"},
		{"GET", "/logs", "/logs", func(h *Handlers) http.HandlerFunc { return h.Logs }, 200, "text/html; charset=utf-8", "Logs"},
		{"GET", "/system", "/system", func(h *Handlers) http.HandlerFunc { return h.System }, 200, "text/html; charset=utf-8", "System"},
		{"GET", "/admin", "/admin", func(h *Handlers) http.HandlerFunc { return h.Admin }, 200, "text/html; charset=utf-8", "Admin"},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(tc.method+" "+tc.pattern, tc.handler(h))
			req := httptest.NewRequest(tc.method, tc.path, nil)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			resp := w.Result()
			if resp.StatusCode != tc.wantStatus {
				t.Errorf("status: got %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			if ct := resp.Header.Get("Content-Type"); ct != tc.wantContent {
				t.Errorf("content-type: got %q, want %q", ct, tc.wantContent)
			}
			body, _ := io.ReadAll(resp.Body)
			if !strings.Contains(string(body), tc.wantBody) {
				t.Errorf("body missing %q; got first 200 chars: %s", tc.wantBody, truncate(string(body), 200))
			}
			if !strings.HasPrefix(strings.TrimSpace(string(body)), "<!doctype html>") {
				t.Errorf("body should start with <!doctype html>; got %s", truncate(string(body), 80))
			}
		})
	}
}

func TestHealthHandler(t *testing.T) {
	h := newTestHandlers(t)
	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	h.Health(w, req)

	resp := w.Result()
	if resp.StatusCode != 200 {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("content-type: %q", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "ok" {
		t.Errorf("body: %q", body)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
