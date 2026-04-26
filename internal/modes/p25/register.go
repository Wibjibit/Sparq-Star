package p25

import (
	"fmt"
	"net/http"

	"github.com/Wibjibit/Sparq-Star/internal/modes"
)

// Register installs the P25 mode's routes on mux.
//
// Route table:
//
//	GET  /modes/p25                       -> handlers.Page
//	POST /api/v1/modes/p25/enable         -> handlers.APIEnable
//	POST /api/v1/modes/p25/disable        -> handlers.APIDisable
//	POST /api/v1/modes/p25/link           -> handlers.APILink
//	POST /api/v1/modes/p25/unlink         -> handlers.APIUnlink
//	GET  /events/p25                      -> handlers.EventsP25
//
// The parent app (internal/app/routes.go) calls Register exactly once per
// mux during server startup. mux and deps.Renderer must be non-nil;
// deps.Helper and deps.SSE may be nil in unit-test contexts that only
// exercise rendering.
func Register(mux *http.ServeMux, deps modes.Deps) error {
	if mux == nil {
		return fmt.Errorf("p25: Register: nil mux")
	}
	if deps.Renderer == nil {
		return fmt.Errorf("p25: Register: nil renderer")
	}
	h := newHandlers(deps)

	mux.HandleFunc("GET /modes/p25", h.Page)
	mux.HandleFunc("POST /api/v1/modes/p25/enable", h.APIEnable)
	mux.HandleFunc("POST /api/v1/modes/p25/disable", h.APIDisable)
	mux.HandleFunc("POST /api/v1/modes/p25/link", h.APILink)
	mux.HandleFunc("POST /api/v1/modes/p25/unlink", h.APIUnlink)
	mux.HandleFunc("GET /events/p25", h.EventsP25)
	return nil
}
