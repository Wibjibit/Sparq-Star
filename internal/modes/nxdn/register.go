package nxdn

import (
	"errors"
	"net/http"

	"github.com/Wibjibit/Sparq-Star/internal/modes"
)

// Register installs every NXDN route onto mux:
//
//   - GET  /modes/nxdn                        -> page render
//   - GET  /events/nxdn                       -> SSE stream
//   - POST /api/v1/modes/nxdn/enable          -> clear /etc/nxdn_paused
//   - POST /api/v1/modes/nxdn/disable         -> create /etc/nxdn_paused
//   - POST /api/v1/modes/nxdn/link            -> RemoteCommand TalkGroup N
//   - POST /api/v1/modes/nxdn/unlink          -> RemoteCommand TalkGroup 9999
//
// The caller owns the mux and is expected to have already wired
// CSRF middleware on /api/v1/*.
func Register(mux *http.ServeMux, deps modes.Deps) error {
	if mux == nil {
		return errors.New("nxdn.Register: nil mux")
	}
	if deps.Renderer == nil {
		return errors.New("nxdn.Register: deps.Renderer nil")
	}

	m := newManager(deps)

	mux.HandleFunc("GET /modes/nxdn", m.page)
	mux.HandleFunc("GET /events/nxdn", m.eventsHandler)
	mux.HandleFunc("POST /api/v1/modes/nxdn/enable", m.apiEnable)
	mux.HandleFunc("POST /api/v1/modes/nxdn/disable", m.apiDisable)
	mux.HandleFunc("POST /api/v1/modes/nxdn/link", m.apiLink)
	mux.HandleFunc("POST /api/v1/modes/nxdn/unlink", m.apiUnlink)

	return nil
}
