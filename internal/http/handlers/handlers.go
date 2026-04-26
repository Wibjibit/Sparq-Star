// Package handlers holds the HTTP handlers mounted by sparq-web. Handlers
// are thin adapters: parse the request, call into helperclient or render
// a template, write a response. Business logic belongs elsewhere.
package handlers

import (
	"log/slog"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/http/render"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// Handlers bundles the dependencies every page handler needs.
//
// SSE and CallsReader are optional — they're nil in unit tests that only
// exercise static page rendering, and populated in main wiring once the
// pipeline and DB layers are ready.
type Handlers struct {
	Renderer        *render.Renderer
	Helper          *helperclient.Client
	Log             *slog.Logger
	SSE             *sse.Hub
	CallsReader     callsRecentReader
	INISource       INISource
	ConfigWriter    ConfigWriter
	CSRFToken       string
	HostlistsDir    string
	HelperHostlists HostlistsRefresher

	// Sysinfo and HelperSystem are populated in Phase 6a by the app
	// wiring in server.go. When nil (unit tests, early boot, helper
	// down) the system handlers degrade gracefully rather than 500.
	Sysinfo      SysinfoReader
	HelperSystem SystemInfoFetcher
}

// New builds a Handlers. The caller keeps ownership of helper/logger.
func New(r *render.Renderer, helper *helperclient.Client, log *slog.Logger) *Handlers {
	return &Handlers{Renderer: r, Helper: helper, Log: log}
}

// WithSSE wires the SSE hub and calls reader into an existing Handlers
// value and returns the same pointer for method chaining in server setup.
func (h *Handlers) WithSSE(hub *sse.Hub, reader callsRecentReader) *Handlers {
	h.SSE = hub
	h.CallsReader = reader
	return h
}
