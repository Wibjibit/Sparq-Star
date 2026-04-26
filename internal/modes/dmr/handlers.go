package dmr

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
)

// handlerSet bundles per-request deps so individual handler methods stay
// small and testable.
type handlerSet struct {
	deps modes.Deps
	mgr  *Manager
}

// errPayload is the shared error envelope (see api-contracts.md §Response
// envelope): {"error":{"code":"...","message":"..."}}.
type errPayload struct {
	Error errBody `json:"error"`
}

type errBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errPayload{Error: errBody{Code: code, Message: msg}})
}

// page renders GET /modes/dmr.
func (hs *handlerSet) page(w http.ResponseWriter, _ *http.Request) {
	data := map[string]any{
		"Title":     "DMR",
		"NavKey":    "modes",
		"CSRFToken": hs.deps.CSRFToken,
		"Networks":  Networks,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := hs.deps.Renderer.Render(w, "pages/modes_dmr.html", data); err != nil {
		if hs.deps.Log != nil {
			hs.deps.Log.Error("render dmr page", "err", err)
		}
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// netReq is the JSON body for enable/disable: {"network":"BM"}.
type netReq struct {
	Network string `json:"network"`
}

func (hs *handlerSet) parseNetReq(r *http.Request) (string, error) {
	var req netReq
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return "", err
		}
	} else {
		if err := r.ParseForm(); err != nil {
			return "", err
		}
		req.Network = r.FormValue("network")
	}
	return req.Network, nil
}

// enable handles POST /api/v1/modes/dmr/enable.
func (hs *handlerSet) enable(w http.ResponseWriter, r *http.Request) {
	net, err := hs.parseNetReq(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if !IsValidNetwork(net) {
		writeErr(w, http.StatusBadRequest, "invalid_network", "unknown network: "+net)
		return
	}
	if err := hs.mgr.Enable(r.Context(), net); err != nil {
		writeErr(w, http.StatusBadGateway, "helper_error", err.Error())
		return
	}
	writeOK(w)
}

// disable handles POST /api/v1/modes/dmr/disable.
func (hs *handlerSet) disable(w http.ResponseWriter, r *http.Request) {
	net, err := hs.parseNetReq(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if !IsValidNetwork(net) {
		writeErr(w, http.StatusBadRequest, "invalid_network", "unknown network: "+net)
		return
	}
	if err := hs.mgr.Disable(r.Context(), net); err != nil {
		writeErr(w, http.StatusBadGateway, "helper_error", err.Error())
		return
	}
	writeOK(w)
}

// linkReq is the JSON body for /link: {"reflector":950,"module":"A"}. Only
// XLX linking is supported at the mutate layer today; BM/TGIF/FreeDMR/DMR+
// targets are plain connected-or-not networks configured via the schema
// config editor.
type linkReq struct {
	Reflector int    `json:"reflector"`
	Module    string `json:"module"`
}

// link handles POST /api/v1/modes/dmr/link.
func (hs *handlerSet) link(w http.ResponseWriter, r *http.Request) {
	var req linkReq
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		n, _ := strconv.Atoi(r.FormValue("reflector"))
		req.Reflector = n
		req.Module = r.FormValue("module")
	}
	if err := hs.mgr.LinkXLX(r.Context(), req.Reflector, strings.ToUpper(req.Module)); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	writeOK(w)
}

// unlink handles POST /api/v1/modes/dmr/unlink.
func (hs *handlerSet) unlink(w http.ResponseWriter, r *http.Request) {
	if err := hs.mgr.UnlinkXLX(r.Context()); err != nil {
		writeErr(w, http.StatusBadGateway, "helper_error", err.Error())
		return
	}
	writeOK(w)
}

// events handles GET /events/dmr.
func (hs *handlerSet) events(w http.ResponseWriter, r *http.Request) {
	if hs.deps.SSE == nil {
		http.Error(w, "sse disabled", http.StatusServiceUnavailable)
		return
	}
	ch := hs.deps.SSE.Channel("dmr")
	lastEventID := r.Header.Get("Last-Event-ID")
	if err := ch.Subscribe(r.Context(), w, lastEventID, nil); err != nil {
		if hs.deps.Log != nil {
			hs.deps.Log.Debug("events/dmr closed", "err", err)
		}
	}
}
