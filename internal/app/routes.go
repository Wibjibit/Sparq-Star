package app

import (
	"fmt"
	"net/http"

	"github.com/Wibjibit/Sparq-Star/internal/http/handlers"
	"github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/modes/dmr"
	"github.com/Wibjibit/Sparq-Star/internal/modes/dstar"
	"github.com/Wibjibit/Sparq-Star/internal/modes/m17"
	"github.com/Wibjibit/Sparq-Star/internal/modes/nxdn"
	"github.com/Wibjibit/Sparq-Star/internal/modes/p25"
	"github.com/Wibjibit/Sparq-Star/internal/modes/pocsag"
	"github.com/Wibjibit/Sparq-Star/internal/modes/ysf"
)

// registerRoutes mounts every sparq-web HTTP handler onto mux. Kept in
// its own file so adding a new route stays a one-line diff and the server
// wiring in server.go remains small.
//
// Per-mode packages own their own routes under /modes/{slug}, /api/v1/modes/
// {slug}/*, and /events/{slug}; each exposes a Register(mux, Deps) function
// that this function calls once at startup. A failure from any Register is
// propagated immediately so we never boot with a partially-wired mux.
func registerRoutes(mux *http.ServeMux, h *handlers.Handlers) error {
	mux.HandleFunc("GET /healthz", h.Health)

	mux.HandleFunc("GET /{$}", h.Dashboard)
	mux.HandleFunc("GET /modes", h.ModesIndex)
	mux.HandleFunc("GET /config", h.ConfigIndex)
	mux.HandleFunc("GET /config/{daemon}", h.ConfigEditor)
	mux.HandleFunc("GET /logs", h.Logs)
	mux.HandleFunc("GET /system", h.System)
	mux.HandleFunc("GET /admin", h.Admin)

	mux.HandleFunc("GET /events/calls", h.EventsCalls)
	mux.HandleFunc("GET /events/hostlists-refresh", h.EventsHostlistsRefresh)
	mux.HandleFunc("GET /events/system", h.EventsSystem)

	mux.HandleFunc("GET /api/v1/system/info", h.APISystemInfo)

	mux.HandleFunc("GET /api/v1/config/{daemon}", h.APIConfigGet)
	mux.HandleFunc("POST /api/v1/config/{daemon}/preview", h.APIConfigPreview)
	mux.HandleFunc("PUT /api/v1/config/{daemon}", h.APIConfigPut)

	mux.HandleFunc("GET /api/v1/hostlists", h.APIHostlistsIndex)
	mux.HandleFunc("GET /api/v1/hostlists/{name}", h.APIHostlistGet)
	mux.HandleFunc("POST /api/v1/hostlists/refresh", h.APIHostlistsRefresh)

	mux.HandleFunc("GET /assets/", h.Assets)

	deps := modes.Deps{
		Helper:       h.Helper,
		SSE:          h.SSE,
		Renderer:     h.Renderer,
		INISource:    h.INISource,
		Log:          h.Log,
		CSRFToken:    h.CSRFToken,
		HostlistsDir: h.HostlistsDir,
		LogsDir:      "/var/log/pi-star",
	}
	for _, reg := range []func(*http.ServeMux, modes.Deps) error{
		dmr.Register, dstar.Register, ysf.Register,
		p25.Register, nxdn.Register, m17.Register, pocsag.Register,
	} {
		if err := reg(mux, deps); err != nil {
			return fmt.Errorf("mode register: %w", err)
		}
	}
	return nil
}
