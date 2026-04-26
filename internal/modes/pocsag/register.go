package pocsag

import (
	"fmt"
	"net/http"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
)

// Register mounts every POCSAG-owned route onto mux:
//
//	GET  /modes/pocsag                         — full page
//	POST /api/v1/modes/pocsag/enable           — clear /etc/pocsag_paused
//	POST /api/v1/modes/pocsag/disable          — create /etc/pocsag_paused
//	POST /api/v1/modes/pocsag/link             — 501 unsupported
//	POST /api/v1/modes/pocsag/unlink           — 501 unsupported
//	GET  /events/pocsag                        — SSE channel
//
// POCSAG's link/unlink endpoints deliberately return 501 because
// DAPNETGateway is push-only from the DAPNET network; no RemoteCommand
// verb exists on that daemon.
func Register(mux *http.ServeMux, deps modes.Deps) error {
	if mux == nil {
		return fmt.Errorf("pocsag: nil mux")
	}
	if deps.Renderer == nil {
		return fmt.Errorf("pocsag: Deps.Renderer is nil")
	}
	mgr := NewManager(asHelper(deps.Helper))

	mux.Handle("GET /modes/pocsag", pageHandler(deps))
	mux.Handle("POST /api/v1/modes/pocsag/enable", enableHandler(mgr, deps))
	mux.Handle("POST /api/v1/modes/pocsag/disable", disableHandler(mgr, deps))
	mux.Handle("POST /api/v1/modes/pocsag/link", linkUnsupportedHandler())
	mux.Handle("POST /api/v1/modes/pocsag/unlink", linkUnsupportedHandler())
	mux.Handle("GET /events/pocsag", eventsHandler(deps))
	return nil
}

// asHelper promotes the concrete client to the narrow HelperClient
// interface. Returns nil when the Deps.Helper is nil so render-only
// tests can still wire the routes.
func asHelper(c *helperclient.Client) HelperClient {
	if c == nil {
		return nil
	}
	return c
}
