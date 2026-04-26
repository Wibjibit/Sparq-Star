package dstar

import (
	"fmt"
	"net/http"

	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
)

// Register mounts the D-Star mode's routes on mux. The orchestrator calls
// this once from internal/app/routes.go after wiring Deps. It installs:
//
//	GET  /modes/dstar                       HTML page (reflector picker)
//	POST /api/v1/modes/dstar/enable         flag file clear
//	POST /api/v1/modes/dstar/disable        flag file set
//	POST /api/v1/modes/dstar/link           501 deferred (see manager.go)
//	POST /api/v1/modes/dstar/unlink         501 deferred (see manager.go)
//	GET  /events/dstar                      SSE link-state stream
//
// Register does NOT start the log tailer. Callers that want live link
// events should spawn NewPublisher(...).Run(ctx) on a background goroutine.
func Register(mux *http.ServeMux, deps modes.Deps) error {
	if mux == nil {
		return fmt.Errorf("dstar: nil mux")
	}
	if deps.Renderer == nil {
		return fmt.Errorf("dstar: nil renderer in deps")
	}

	mgr := NewManager(deps.Helper)
	h := newHandler(deps, mgr)

	mux.HandleFunc("GET /modes/dstar", h.page)
	mux.HandleFunc("POST /api/v1/modes/dstar/enable", h.enable)
	mux.HandleFunc("POST /api/v1/modes/dstar/disable", h.disable)
	mux.HandleFunc("POST /api/v1/modes/dstar/link", h.linkOrUnlink)
	mux.HandleFunc("POST /api/v1/modes/dstar/unlink", h.linkOrUnlink)
	mux.HandleFunc("GET /events/dstar", h.events)
	return nil
}
