package dmr

import (
	"errors"
	"net/http"

	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
)

// Register mounts the DMR mode's routes onto mux. Call once from the
// parent app wiring after Deps is populated. Returns an error if required
// dependencies are nil so startup fails loudly rather than silently
// serving 500s at request time.
//
// Route table installed:
//
//	GET  /modes/dmr
//	POST /api/v1/modes/dmr/enable
//	POST /api/v1/modes/dmr/disable
//	POST /api/v1/modes/dmr/link
//	POST /api/v1/modes/dmr/unlink
//	GET  /events/dmr
func Register(mux *http.ServeMux, deps modes.Deps) error {
	if mux == nil {
		return errors.New("dmr.Register: nil mux")
	}
	if deps.Renderer == nil {
		return errors.New("dmr.Register: nil Renderer")
	}

	mgr := NewManager(deps.Helper, deps.INISource, deps.Log)
	hs := &handlerSet{deps: deps, mgr: mgr}

	mux.HandleFunc("GET /modes/dmr", hs.page)
	mux.HandleFunc("POST /api/v1/modes/dmr/enable", hs.enable)
	mux.HandleFunc("POST /api/v1/modes/dmr/disable", hs.disable)
	mux.HandleFunc("POST /api/v1/modes/dmr/link", hs.link)
	mux.HandleFunc("POST /api/v1/modes/dmr/unlink", hs.unlink)
	mux.HandleFunc("GET /events/dmr", hs.events)

	return nil
}
