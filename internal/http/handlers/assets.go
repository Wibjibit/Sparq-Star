package handlers

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	sparq "github.com/Wibjibit/Sparq-Star"
)

// assetCacheControl is deliberately short in Phase 2 (1 day). Phase 7 will
// ship hashed filenames and switch to "immutable" + 1 year.
const assetCacheControl = "public, max-age=86400"

// Assets serves /assets/* from the embedded FS. The handler is mounted at
// "/assets/" and strips the leading slash itself.
func (h *Handlers) Assets(w http.ResponseWriter, r *http.Request) {
	// URL path is "/assets/css/dist/sparq.css"; strip the leading "/" to
	// get the embed path which also starts with "assets/...".
	embedPath := strings.TrimPrefix(r.URL.Path, "/")
	if !strings.HasPrefix(embedPath, "assets/") {
		http.NotFound(w, r)
		return
	}
	// Reject any dot-dot in the path. embed.FS already refuses these but
	// we short-circuit with a 404 for clarity.
	if strings.Contains(embedPath, "..") {
		http.NotFound(w, r)
		return
	}

	data, err := fs.ReadFile(sparq.AssetsFS, embedPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	ct := contentTypeFor(embedPath)
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", assetCacheControl)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// contentTypeFor picks a sensible Content-Type for the asset. mime.TypeByExtension
// handles most cases but is inconsistent about woff2 and svg across platforms,
// so those are forced explicitly.
func contentTypeFor(p string) string {
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "application/javascript; charset=utf-8"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	case ".svg":
		return "image/svg+xml"
	case ".json":
		return "application/json"
	case ".html":
		return "text/html; charset=utf-8"
	}
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct
	}
	return "application/octet-stream"
}
