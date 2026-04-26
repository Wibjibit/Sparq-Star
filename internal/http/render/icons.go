// Package render exposes HTML-template helpers shared across Sparq's http
// handlers. This file owns the Lucide icon helper: a FuncMap function that
// turns `{{ icon "dashboard" "h-4 w-4" }}` into an SVG `<use>` reference
// against the sprite shipped at /assets/icons/lucide.svg.
//
// The set of known icons is parsed once from assets/icons.yaml (embedded via
// go:embed). Callers that construct a FuncMap pass the result of KnownIcons()
// into IconFunc to get a render helper that refuses unknown names.
package render

import (
	_ "embed"
	"fmt"
	"html"
	"html/template"
	"log/slog"
	"os"
	"strings"
)

// spriteHref is the public path at which Sparq serves the Lucide sprite.
// Pages reference symbols as `<use href="/assets/icons/lucide.svg#icon-<name>">`.
const spriteHref = "/assets/icons/lucide.svg"

// iconsManifest is the raw bytes of assets/icons.yaml baked into the binary.
// The manifest is the single source of truth for which icons are shipped;
// the sprite (assets/icons/lucide.svg) is generated from the same file via
// scripts/build-icons.sh.
//
//go:embed icons.yaml.embed
var iconsManifest []byte

// KnownIcons returns the set of icon names declared in assets/icons.yaml.
// The set is used by IconFunc to validate calls at render time.
//
// The parser accepts the tiny subset of YAML our manifest actually uses:
// a top-level `icons:` key whose value is a sequence of mappings, each
// containing at minimum a `name:` field. Comments and blank lines are
// ignored. Anything more exotic should be rejected by scripts/build-icons.sh
// before the manifest ever reaches this code path.
func KnownIcons() map[string]struct{} {
	return parseIconNames(iconsManifest)
}

func parseIconNames(raw []byte) map[string]struct{} {
	out := make(map[string]struct{})
	inIcons := false
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if trimmed == "icons:" {
			inIcons = true
			continue
		}
		if !inIcons {
			continue
		}
		// We only care about `name:` keys; `src:` / `use:` are consumed by
		// the build script. List items start with "- name:" but may also
		// appear as bare "name:" continuations of the previous "- ".
		var key, value string
		switch {
		case strings.HasPrefix(trimmed, "- name:"):
			key = "name"
			value = strings.TrimSpace(strings.TrimPrefix(trimmed, "- name:"))
		case strings.HasPrefix(trimmed, "name:"):
			key = "name"
			value = strings.TrimSpace(strings.TrimPrefix(trimmed, "name:"))
		}
		if key == "name" && value != "" {
			out[value] = struct{}{}
		}
	}
	return out
}

// IconFunc returns a template.FuncMap helper bound to the supplied icon set.
// The returned function is safe to call from templates as
// `{{ icon "dashboard" "h-4 w-4" }}` and renders:
//
//	<svg class="h-4 w-4" aria-hidden="true" focusable="false">
//	  <use href="/assets/icons/lucide.svg#icon-dashboard"></use>
//	</svg>
//
// If the caller asks for an icon the manifest does not know about, the
// helper emits a visible red fallback rectangle so the missing glyph is
// caught during dev work instead of silently rendering as empty space. It
// also logs via slog with the icon name so production operators see the
// problem in the structured log stream.
func IconFunc(known map[string]struct{}) func(name, class string) template.HTML {
	return func(name, class string) template.HTML {
		if _, ok := known[name]; !ok {
			slog.Warn("render.icon: unknown icon requested",
				"name", name, "class", class)
			// In dev (SPARQ_ENV unset or =dev) we panic so the missing icon
			// is impossible to overlook. In any other environment we fall
			// back to a visible red marker rather than crashing the page.
			if env := os.Getenv("SPARQ_ENV"); env == "" || env == "dev" {
				panic(fmt.Sprintf("render.icon: unknown icon %q", name))
			}
			return fallbackHTML(name, class)
		}
		var b strings.Builder
		b.WriteString(`<svg class="`)
		b.WriteString(html.EscapeString(class))
		b.WriteString(`" aria-hidden="true" focusable="false"><use href="`)
		b.WriteString(spriteHref)
		b.WriteString(`#icon-`)
		b.WriteString(html.EscapeString(name))
		b.WriteString(`"></use></svg>`)
		return template.HTML(b.String())
	}
}

func fallbackHTML(name, class string) template.HTML {
	var b strings.Builder
	b.WriteString(`<svg class="`)
	b.WriteString(html.EscapeString(class))
	b.WriteString(`" role="img" aria-label="missing icon: `)
	b.WriteString(html.EscapeString(name))
	b.WriteString(`" viewBox="0 0 24 24" fill="none" stroke="#ef4444" stroke-width="2">`)
	b.WriteString(`<rect x="3" y="3" width="18" height="18" rx="2"/>`)
	b.WriteString(`<line x1="3" y1="3" x2="21" y2="21"/>`)
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}
