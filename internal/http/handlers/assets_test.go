package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAssetsContentTypes(t *testing.T) {
	h := newTestHandlers(t)

	cases := []struct {
		path    string
		wantCT  string
		prefix  string // optional body prefix check
		mustHit bool
	}{
		{"/assets/css/dist/sparq.css", "text/css; charset=utf-8", "", true},
		{"/assets/js/htmx.min.js", "application/javascript; charset=utf-8", "", true},
		{"/assets/js/alpine.min.js", "application/javascript; charset=utf-8", "", true},
		{"/assets/js/sparq.js", "application/javascript; charset=utf-8", "", true},
		{"/assets/icons/lucide.svg", "image/svg+xml", "<svg", true},
		{"/assets/fonts/InterVariable.woff2", "font/woff2", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", tc.path, nil)
			w := httptest.NewRecorder()
			h.Assets(w, req)

			resp := w.Result()
			if tc.mustHit && resp.StatusCode != 200 {
				t.Fatalf("status %d", resp.StatusCode)
			}
			if ct := resp.Header.Get("Content-Type"); ct != tc.wantCT {
				t.Errorf("content-type: got %q, want %q", ct, tc.wantCT)
			}
			if cc := resp.Header.Get("Cache-Control"); cc == "" {
				t.Errorf("cache-control not set")
			}
			if tc.prefix != "" {
				body, _ := io.ReadAll(resp.Body)
				if !strings.Contains(string(body), tc.prefix) {
					t.Errorf("body missing %q", tc.prefix)
				}
			}
		})
	}
}

func TestAssetsPathTraversal(t *testing.T) {
	h := newTestHandlers(t)
	req := httptest.NewRequest("GET", "/assets/../embed.go", nil)
	w := httptest.NewRecorder()
	h.Assets(w, req)
	if w.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Result().StatusCode)
	}
}

func TestAssetsMissing(t *testing.T) {
	h := newTestHandlers(t)
	req := httptest.NewRequest("GET", "/assets/does/not/exist.css", nil)
	w := httptest.NewRecorder()
	h.Assets(w, req)
	if w.Result().StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Result().StatusCode)
	}
}
