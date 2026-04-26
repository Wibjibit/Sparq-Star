// Package middleware holds small HTTP wrappers used by sparq-web.
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
)

// CSRF guards mutating requests under /api/v1/* with a server-generated
// token delivered to the browser in the <meta name="csrf-token"> tag and
// echoed back on every HTMX request via the X-CSRF-Token header.
type CSRF struct {
	Token string
}

// NewCSRF generates a random 32-byte (hex-encoded) token at server start.
func NewCSRF() (*CSRF, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return nil, err
	}
	return &CSRF{Token: hex.EncodeToString(buf[:])}, nil
}

// Wrap returns an http.Handler that rejects mutating /api/v1/* requests
// whose X-CSRF-Token header does not match c.Token. GET/HEAD pass through
// regardless; non-API paths also pass through since HTML form POSTs are
// not part of the Sparq surface.
func (c *CSRF) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c.needsCheck(r) && r.Header.Get("X-CSRF-Token") != c.Token {
			http.Error(w, "csrf token mismatch", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (c *CSRF) needsCheck(r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, "/api/v1/") {
		return false
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}
