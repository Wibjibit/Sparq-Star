// Package ysf is the YSF (System Fusion / FCS) mode sub-package. It owns
// the GET /modes/ysf page, the /api/v1/modes/ysf/* JSON API for enable,
// disable, link, and unlink, and the /events/ysf SSE channel that streams
// live link-state changes parsed from YSFGateway's log.
package ysf

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
)

// Register mounts the YSF routes onto mux. Called once from internal/app/
// routes.go after the shared handlers have been built. deps carries the
// helper client, SSE hub, renderer, INI source, logger, and LogsDir so the
// YSF sub-package can do its work without reaching into the parent app.
func Register(mux *http.ServeMux, deps modes.Deps) error {
	if mux == nil {
		return errors.New("modes/ysf: nil mux")
	}
	if deps.Renderer == nil {
		return errors.New("modes/ysf: nil Renderer")
	}

	log := deps.Log
	if log == nil {
		log = slog.Default()
	}

	mgr := &manager{
		helper:       deps.Helper,
		iniSource:    deps.INISource,
		hostlistsDir: deps.HostlistsDir,
		log:          log,
	}
	h := &handlers{
		deps: deps,
		log:  log,
		mgr:  mgr,
	}

	mux.HandleFunc("GET /modes/ysf", h.page)
	mux.HandleFunc("POST /api/v1/modes/ysf/enable", h.apiEnable)
	mux.HandleFunc("POST /api/v1/modes/ysf/disable", h.apiDisable)
	mux.HandleFunc("POST /api/v1/modes/ysf/link", h.apiLink)
	mux.HandleFunc("POST /api/v1/modes/ysf/unlink", h.apiUnlink)
	mux.HandleFunc("GET /events/ysf", h.eventsYSF)

	// Kick off the background log-tail producer. Cancelled when deps.Ctx is
	// nil (no wiring) or when the caller's context completes. We tolerate
	// nil helper/SSE for unit-test renders — events.go guards internally.
	if deps.SSE != nil {
		go runEventProducer(context.Background(), deps, log)
	}

	return nil
}

// mgrLinkArgs is the {"type":"ysf"|"fcs","id":"12345"} body the link
// endpoint accepts. Kept adjacent to Register so the route table and the
// body shape are visible together. Consumed by handlers.apiLink.
type mgrLinkArgs struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// ensure helperclient compile-time reference — used by siblings.
var _ = helperclient.DaemonYsfgateway
