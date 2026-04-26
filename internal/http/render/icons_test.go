package render

import (
	"html/template"
	"os"
	"strings"
	"testing"
)

// TestKnownIcons asserts the embedded manifest parses, that we ship a
// reasonable number of icons, and that a handful of representative names
// the Sparq shell will definitely call are present.
func TestKnownIcons(t *testing.T) {
	got := KnownIcons()

	if len(got) < 40 {
		t.Fatalf("expected at least 40 icons in manifest, got %d", len(got))
	}

	for _, name := range []string{
		"dashboard", "modes", "configuration", "logs", "system", "admin",
		"menu", "sun", "moon", "check-circle-2", "alert-triangle", "x-circle",
	} {
		if _, ok := got[name]; !ok {
			t.Errorf("icon %q missing from manifest", name)
		}
	}
}

// TestIconFuncHappyPath renders a known icon and asserts the returned HTML
// has the expected shape, escapes the class attribute, and is typed as
// template.HTML so html/template does not double-escape it downstream.
func TestIconFuncHappyPath(t *testing.T) {
	icon := IconFunc(map[string]struct{}{"dashboard": {}})

	out := icon("dashboard", "h-4 w-4")
	want := `<svg class="h-4 w-4" aria-hidden="true" focusable="false">` +
		`<use href="/assets/icons/lucide.svg#icon-dashboard"></use></svg>`
	if string(out) != want {
		t.Fatalf("unexpected output.\n got: %s\nwant: %s", out, want)
	}

	// Ensure the return type is template.HTML so {{ icon ... }} in a
	// template renders the SVG rather than escaping it back to text.
	var _ template.HTML = out

	// And that using it inside a template does not double-escape the markup.
	tmpl := template.Must(template.New("t").
		Funcs(template.FuncMap{"icon": icon}).
		Parse(`{{ icon "dashboard" "h-5 w-5" }}`))
	var sb strings.Builder
	if err := tmpl.Execute(&sb, nil); err != nil {
		t.Fatalf("template execute: %v", err)
	}
	if !strings.Contains(sb.String(), `<svg class="h-5 w-5"`) {
		t.Fatalf("template output was escaped: %q", sb.String())
	}
	if strings.Contains(sb.String(), "&lt;svg") {
		t.Fatalf("template double-escaped the SVG: %q", sb.String())
	}
}

// TestIconFuncClassEscaping ensures a malicious class attribute cannot
// break out of the attribute context.
func TestIconFuncClassEscaping(t *testing.T) {
	icon := IconFunc(map[string]struct{}{"x": {}})

	out := string(icon("x", `evil" onclick="alert(1)`))
	if strings.Contains(out, `onclick=`) && !strings.Contains(out, `&#34;`) {
		t.Fatalf("class attribute was not escaped: %s", out)
	}
	if !strings.HasPrefix(out, `<svg class="evil&#34;`) {
		t.Fatalf("unexpected escaping of class attribute: %s", out)
	}
}

// TestIconFuncUnknownPanicsInDev asserts that asking for an unknown icon
// in a dev-like environment panics loudly so authors notice immediately.
func TestIconFuncUnknownPanicsInDev(t *testing.T) {
	t.Setenv("SPARQ_ENV", "dev")

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic for unknown icon in dev")
		}
		if !strings.Contains(r.(string), "ghost") {
			t.Fatalf("panic message should mention the icon name, got %v", r)
		}
	}()

	icon := IconFunc(map[string]struct{}{"dashboard": {}})
	_ = icon("ghost", "h-4 w-4")
}

// TestIconFuncUnknownFallsBackInProd asserts that in a production-like
// environment an unknown icon renders a visible red marker and does not
// crash the page. The marker is still typed as template.HTML.
func TestIconFuncUnknownFallsBackInProd(t *testing.T) {
	// Explicitly set to something other than "" / "dev".
	if err := os.Setenv("SPARQ_ENV", "prod"); err != nil {
		t.Fatalf("setenv: %v", err)
	}
	t.Cleanup(func() { _ = os.Unsetenv("SPARQ_ENV") })

	icon := IconFunc(map[string]struct{}{"dashboard": {}})
	out := icon("ghost", "h-4 w-4")

	s := string(out)
	if !strings.Contains(s, "missing icon: ghost") {
		t.Fatalf("fallback should name the missing icon, got %s", s)
	}
	if !strings.Contains(s, `stroke="#ef4444"`) {
		t.Fatalf("fallback should be red so it is visually obvious, got %s", s)
	}
	if !strings.HasPrefix(s, `<svg class="h-4 w-4"`) {
		t.Fatalf("fallback should preserve the supplied class, got %s", s)
	}

	var _ template.HTML = out
}

// TestSpriteContainsEveryManifestIcon guards the contract that every name
// listed in icons.yaml actually has a <symbol id="icon-<name>"> entry in
// the generated sprite. If this test fails, re-run scripts/build-icons.sh.
func TestSpriteContainsEveryManifestIcon(t *testing.T) {
	sprite, err := os.ReadFile("../../../assets/icons/lucide.svg")
	if err != nil {
		t.Fatalf("read sprite: %v", err)
	}
	body := string(sprite)
	for name := range KnownIcons() {
		needle := `id="icon-` + name + `"`
		if !strings.Contains(body, needle) {
			t.Errorf("sprite missing symbol for %q (needle %q)", name, needle)
		}
	}
}
