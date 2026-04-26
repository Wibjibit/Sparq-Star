package render

import (
	"bytes"
	"strings"
	"testing"
)

// TestRendererBaseShell asserts the base layout renders with every nav
// item, the theme toggle, the ARIA live region, the skip link, and the
// daisyUI data-theme attribute.
func TestRendererBaseShell(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}

	data := map[string]any{
		"Title":  "Dashboard",
		"NavKey": "dashboard",
		"Nav": []map[string]string{
			{"Key": "dashboard", "Label": "Dashboard", "Icon": "dashboard", "Href": "/"},
			{"Key": "modes", "Label": "Modes", "Icon": "modes", "Href": "/modes"},
			{"Key": "config", "Label": "Configuration", "Icon": "configuration", "Href": "/config"},
			{"Key": "logs", "Label": "Logs", "Icon": "logs", "Href": "/logs"},
			{"Key": "system", "Label": "System", "Icon": "system", "Href": "/system"},
			{"Key": "admin", "Label": "Admin", "Icon": "admin", "Href": "/admin"},
		},
	}

	var buf bytes.Buffer
	if err := r.Render(&buf, "pages/dashboard.html", data); err != nil {
		t.Fatalf("render dashboard: %v", err)
	}
	body := buf.String()

	mustContain(t, body, "<!doctype html>", "html doctype")
	mustContain(t, body, `data-theme="sparq-dark"`, "default theme attribute")
	mustContain(t, body, `id="sparq-live"`, "aria live region")
	mustContain(t, body, `aria-live="polite"`, "aria-live attr")
	mustContain(t, body, "Skip to content", "skip link label")
	mustContain(t, body, "data-theme-toggle", "theme toggle hook")

	for _, label := range []string{"Dashboard", "Modes", "Configuration", "Logs", "System", "Admin"} {
		if !strings.Contains(body, label) {
			t.Errorf("expected nav label %q in body", label)
		}
	}

	if strings.Contains(body, "{{") || strings.Contains(body, "}}") {
		t.Errorf("template braces leaked into output")
	}

	mustContain(t, body, `href="/assets/css/dist/sparq.css"`, "css link")
	mustContain(t, body, `src="/assets/js/htmx.min.js"`, "htmx script")
	mustContain(t, body, `src="/assets/js/alpine.min.js"`, "alpine script")
	mustContain(t, body, `src="/assets/js/sparq.js"`, "sparq script")

	mustContain(t, body, "0.1.0-phase2", "version footer")
}

// TestRendererKnownPages sanity-checks that every page name we rely on
// was parsed without error.
func TestRendererKnownPages(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}
	want := []string{
		"pages/dashboard.html",
		"pages/modes_index.html",
		"pages/modes_dmr.html",
		"pages/modes_ysf.html",
		"pages/modes_dstar.html",
		"pages/config_index.html",
		"pages/config_editor.html",
		"pages/logs.html",
		"pages/system.html",
		"pages/admin.html",
	}
	have := make(map[string]struct{})
	for _, n := range r.Names() {
		have[n] = struct{}{}
	}
	for _, n := range want {
		if _, ok := have[n]; !ok {
			t.Errorf("renderer is missing page %q", n)
		}
	}
}

// TestRendererUnknownPage returns a real error (not a panic) for a typo.
func TestRendererUnknownPage(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}
	var buf bytes.Buffer
	if err := r.Render(&buf, "pages/does_not_exist.html", map[string]any{}); err == nil {
		t.Fatal("expected error for unknown template")
	}
}

// TestRendererDictFunc covers the template-helper contract used by every
// partial invocation.
func TestRendererDictFunc(t *testing.T) {
	out, err := dictFunc("a", 1, "b", "two")
	if err != nil {
		t.Fatalf("dict: %v", err)
	}
	if out["a"].(int) != 1 || out["b"].(string) != "two" {
		t.Fatalf("unexpected dict output: %#v", out)
	}
	if _, err := dictFunc("a"); err == nil {
		t.Fatal("expected error on odd argument count")
	}
	if _, err := dictFunc(1, 2); err == nil {
		t.Fatal("expected error on non-string key")
	}
}

// TestRendererSafeURL blocks javascript: URLs.
func TestRendererSafeURL(t *testing.T) {
	if got := safeURLFunc("https://example.com"); string(got) != "https://example.com" {
		t.Errorf("https kept: %q", got)
	}
	if got := safeURLFunc("javascript:alert(1)"); string(got) != "" {
		t.Errorf("javascript: should be stripped, got %q", got)
	}
}

func mustContain(t *testing.T, body, needle, what string) {
	t.Helper()
	if !strings.Contains(body, needle) {
		t.Errorf("rendered body missing %s (%q)", what, needle)
	}
}
