package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRF_NewTokenUnique(t *testing.T) {
	a, err := NewCSRF()
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewCSRF()
	if err != nil {
		t.Fatal(err)
	}
	if a.Token == "" || len(a.Token) != 64 {
		t.Errorf("token len=%d want 64", len(a.Token))
	}
	if a.Token == b.Token {
		t.Error("expected distinct tokens")
	}
}

func TestCSRF_Wrap(t *testing.T) {
	c := &CSRF{Token: "abc"}
	called := false
	h := c.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	cases := []struct {
		name       string
		method     string
		path       string
		token      string
		wantStatus int
		wantCalled bool
	}{
		{"GET api no token passes", http.MethodGet, "/api/v1/config/foo", "", http.StatusOK, true},
		{"POST api correct token", http.MethodPost, "/api/v1/config/foo", "abc", http.StatusOK, true},
		{"POST api wrong token", http.MethodPost, "/api/v1/config/foo", "nope", http.StatusForbidden, false},
		{"POST api missing token", http.MethodPost, "/api/v1/config/foo", "", http.StatusForbidden, false},
		{"PUT api correct", http.MethodPut, "/api/v1/config/foo", "abc", http.StatusOK, true},
		{"DELETE api wrong", http.MethodDelete, "/api/v1/config/foo", "x", http.StatusForbidden, false},
		{"POST non-api skip", http.MethodPost, "/other/thing", "", http.StatusOK, true},
		{"GET page no token", http.MethodGet, "/config/mmdvmhost", "", http.StatusOK, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called = false
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.token != "" {
				req.Header.Set("X-CSRF-Token", tc.token)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Errorf("status=%d want %d", rec.Code, tc.wantStatus)
			}
			if called != tc.wantCalled {
				t.Errorf("called=%v want %v", called, tc.wantCalled)
			}
		})
	}
}
