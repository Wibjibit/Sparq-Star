package pocsag

import (
	"encoding/json"
	"net/http"

	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
)

// pageData is the struct fed to modes_pocsag.html.
type pageData struct {
	Title     string
	CSRFToken string
}

// pageHandler renders GET /modes/pocsag.
func pageHandler(deps modes.Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data := pageData{
			Title:     "POCSAG",
			CSRFToken: deps.CSRFToken,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := deps.Renderer.Render(w, "pages/modes_pocsag.html", data); err != nil {
			if deps.Log != nil {
				deps.Log.Error("pocsag: render page", "err", err)
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
}

// enableHandler toggles /etc/pocsag_paused = false via helper.
func enableHandler(mgr *Manager, deps modes.Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := mgr.Enable(r.Context()); err != nil {
			if deps.Log != nil {
				deps.Log.Error("pocsag: enable", "err", err)
			}
			writeHelperError(w, err)
			return
		}
		writeOK(w)
	}
}

// disableHandler toggles /etc/pocsag_paused = true via helper.
func disableHandler(mgr *Manager, deps modes.Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := mgr.Disable(r.Context()); err != nil {
			if deps.Log != nil {
				deps.Log.Error("pocsag: disable", "err", err)
			}
			writeHelperError(w, err)
			return
		}
		writeOK(w)
	}
}

// linkUnsupportedHandler serves POST /api/v1/modes/pocsag/{link,unlink}.
// POCSAG is push-only from the DAPNET network; no link verb exists on
// DAPNETGateway. Returns 501 so clients don't retry.
func linkUnsupportedHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusNotImplemented)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{
				"code":    "unsupported",
				"message": "POCSAG is push-only — no link verb exists",
			},
		})
	}
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func writeHelperError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    "helper_error",
			"message": err.Error(),
		},
	})
}
