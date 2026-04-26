// Package m17 hosts the M17 mode sub-package. It mounts:
//   - GET  /modes/m17                         — full page (free-text reflector entry)
//   - POST /api/v1/modes/m17/enable           — clears /etc/m17_paused
//   - POST /api/v1/modes/m17/disable          — sets   /etc/m17_paused
//   - POST /api/v1/modes/m17/link             — M17Link(target) over RemoteCommand UDP
//   - POST /api/v1/modes/m17/unlink           — M17Unlink over RemoteCommand UDP
//   - GET  /events/m17                        — live link/status SSE
//
// Unlike DMR/YSF/P25/NXDN, M17 has no bundled hostlist — the UI is a
// free-text entry with regex validation. The M17Gateway RemoteCommand UDP
// port is NOT hardcoded; it is read from /etc/m17gateway via deps.INISource.
package m17

import (
	"fmt"
	"net/http"

	"github.com/Wibjibit/Sparq-Star/internal/modes"
)

// Register wires the M17 routes onto mux using deps. The caller retains
// ownership of every dep; this function never mutates them.
func Register(mux *http.ServeMux, deps modes.Deps) error {
	if mux == nil {
		return fmt.Errorf("modes/m17: nil mux")
	}
	if deps.Renderer == nil {
		return fmt.Errorf("modes/m17: nil renderer")
	}
	mgr := newManager(deps)

	mux.HandleFunc("GET /modes/m17", mgr.page)
	mux.HandleFunc("POST /api/v1/modes/m17/enable", mgr.apiEnable)
	mux.HandleFunc("POST /api/v1/modes/m17/disable", mgr.apiDisable)
	mux.HandleFunc("POST /api/v1/modes/m17/link", mgr.apiLink)
	mux.HandleFunc("POST /api/v1/modes/m17/unlink", mgr.apiUnlink)
	mux.HandleFunc("GET /events/m17", mgr.events)
	return nil
}
