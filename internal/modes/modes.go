// Package modes holds the per-mode managers (DMR, D-Star, YSF, P25, NXDN,
// M17, POCSAG). Each mode lives in its own sub-package and exposes a
// Register(mux, Deps) function that mounts its own routes: the GET /modes/{slug}
// page, the /api/v1/modes/{slug}/* API routes, and the /events/{slug} SSE
// channel. The parent app wires the seven Register calls from one place in
// routes.go.
//
// File-ownership rule for Phase 5: each per-mode sub-package owns its own
// directory only; no per-mode package edits internal/app/routes.go,
// internal/http/handlers/{handlers,pages}.go, or any sibling mode package.
package modes

import (
	"log/slog"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/http/handlers"
	"github.com/Wibjibit/Sparq-Star/internal/http/render"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// Deps is the dependency set a mode sub-package receives from the parent app.
// All fields are shared, read-only from the mode's perspective — mode packages
// never mutate them. Helper may be nil in unit tests that exercise rendering
// only; all other fields are expected to be non-nil at runtime.
type Deps struct {
	Helper    *helperclient.Client
	SSE       *sse.Hub
	Renderer  *render.Renderer
	INISource handlers.INISource
	Log       *slog.Logger
	CSRFToken string

	// HostlistsDir is the on-disk directory holding the canonical reflector /
	// talkgroup lists that HostlistsRefresh populates (typically
	// /usr/local/etc). Mode packages read these to build reflector pickers.
	HostlistsDir string

	// LogsDir is the on-disk directory holding daemon log files
	// (typically /var/log/pi-star). Mode packages tail per-mode logs here
	// to derive live link state for the /events/{slug} SSE channel.
	LogsDir string
}
