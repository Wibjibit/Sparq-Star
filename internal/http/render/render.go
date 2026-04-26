// Package render owns the html/template machinery for sparq-web.
//
// The Renderer parses every layout, page, and partial once at process
// startup. Each page is held as its own clone of the shared base set so
// the {{ define "content" }} (and "title", "page_nav") blocks don't collide
// between pages. Handlers call Render(w, "pages/<name>.html", data) and
// the renderer executes the base layout with that page's block overrides.
package render

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/url"
	"path"
	"reflect"
	"sort"
	"strings"

	sparq "github.com/Wibjibit/Sparq-Star"
)

const (
	baseName    = "layouts/base.html"
	pagesDir    = "assets/templates/pages"
	partialsDir = "assets/templates/partials"
	layoutsDir  = "assets/templates/layouts"
)

// Renderer is the entry point for html/template rendering. It holds one
// pre-parsed *template.Template per page plus the shared FuncMap.
type Renderer struct {
	pages map[string]*template.Template
}

// NewRenderer loads every template from the embedded FS and returns a
// renderer ready to serve handlers.
func NewRenderer() (*Renderer, error) {
	return newRenderer(sparq.TemplatesFS)
}

// newRenderer is split out so tests can swap in a synthetic FS.
func newRenderer(tmplFS fs.FS) (*Renderer, error) {
	funcs := template.FuncMap{
		"icon":    IconFunc(KnownIcons()),
		"version": func() string { return version() },
		"dict":    dictFunc,
		"list":    listFunc,
		"safeURL": safeURLFunc,
		"tern":    ternFunc,
		"field":   fieldFunc,
	}

	layoutPath := path.Join("assets", "templates", baseName)
	partialPaths, err := listFilesByExt(tmplFS, partialsDir, ".html")
	if err != nil {
		return nil, fmt.Errorf("render: list partials: %w", err)
	}
	pagePaths, err := listFilesByExt(tmplFS, pagesDir, ".html")
	if err != nil {
		return nil, fmt.Errorf("render: list pages: %w", err)
	}
	if len(pagePaths) == 0 {
		return nil, errors.New("render: no page templates found")
	}

	// Parse the shared base: layout + every partial. Pages are not in this
	// set because each page defines blocks (content, title, ...) that
	// would collide if we parsed them together.
	shared := template.New(baseName).Funcs(funcs)
	shared, err = shared.ParseFS(tmplFS, append([]string{layoutPath}, partialPaths...)...)
	if err != nil {
		return nil, fmt.Errorf("render: parse shared: %w", err)
	}

	pages := make(map[string]*template.Template, len(pagePaths))
	for _, p := range pagePaths {
		name, err := pageName(p)
		if err != nil {
			return nil, err
		}
		clone, err := shared.Clone()
		if err != nil {
			return nil, fmt.Errorf("render: clone shared for %s: %w", name, err)
		}
		if _, err := clone.ParseFS(tmplFS, p); err != nil {
			return nil, fmt.Errorf("render: parse %s: %w", name, err)
		}
		pages[name] = clone
	}

	return &Renderer{pages: pages}, nil
}

// Render executes the page template named like "pages/dashboard.html"
// against w, using the shared base layout. Unknown names return an error
// rather than a 500 further downstream.
func (r *Renderer) Render(w io.Writer, name string, data any) error {
	tmpl, ok := r.pages[name]
	if !ok {
		return fmt.Errorf("render: unknown template %q", name)
	}
	// Render into a buffer first so a template execution error never
	// produces a half-written HTTP response body.
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, baseName, data); err != nil {
		return fmt.Errorf("render: execute %s: %w", name, err)
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// RenderPartial executes a named partial (e.g. "partials/diff_preview.html")
// against data. Intended for HTMX fragment responses.
func (r *Renderer) RenderPartial(w io.Writer, name string, data any) error {
	for _, tmpl := range r.pages {
		if t := tmpl.Lookup(name); t != nil {
			var buf bytes.Buffer
			if err := t.Execute(&buf, data); err != nil {
				return fmt.Errorf("render: execute partial %s: %w", name, err)
			}
			_, err := w.Write(buf.Bytes())
			return err
		}
	}
	return fmt.Errorf("render: unknown partial %q", name)
}

// Names returns the set of page templates known to the renderer. Test-only
// convenience; callers should never branch on this at request time.
func (r *Renderer) Names() []string {
	out := make([]string, 0, len(r.pages))
	for k := range r.pages {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// pageName turns the full embedded path of a page file into the name
// handlers pass to Render — e.g. "assets/templates/pages/dashboard.html"
// -> "pages/dashboard.html".
func pageName(p string) (string, error) {
	prefix := "assets/templates/"
	if !strings.HasPrefix(p, prefix) {
		return "", fmt.Errorf("render: unexpected template path %q", p)
	}
	return strings.TrimPrefix(p, prefix), nil
}

func listFilesByExt(fsys fs.FS, dir, ext string) ([]string, error) {
	var out []string
	err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(p, ext) {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

// dictFunc builds a map[string]any from alternating key/value arguments.
// Template partials use this to pass named fields: {{ template "x.html"
// (dict "Name" "foo" "Value" 1) }}.
func dictFunc(kv ...any) (map[string]any, error) {
	if len(kv)%2 != 0 {
		return nil, errors.New("render.dict: odd argument count")
	}
	out := make(map[string]any, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			return nil, fmt.Errorf("render.dict: key %d is %T not string", i, kv[i])
		}
		out[k] = kv[i+1]
	}
	return out, nil
}

// listFunc returns its arguments as a []any. Lets template authors pass a
// literal list into a partial: {{ template "x.html" (list "a" "b") }}.
func listFunc(items ...any) []any {
	return items
}

// safeURLFunc trims the string to a URL type the template engine won't
// re-escape. The input is parsed and re-stringified so attackers can't
// smuggle JavaScript schemes through.
func safeURLFunc(s string) template.URL {
	u, err := url.Parse(s)
	if err != nil {
		return template.URL("")
	}
	switch strings.ToLower(u.Scheme) {
	case "", "http", "https", "mailto":
		return template.URL(u.String())
	}
	return template.URL("")
}

// fieldFunc looks up a named field on v where v may be a struct, pointer to
// struct, or map[string]any. Missing fields return the zero value of type
// any (nil). Lets partials accept either the legacy narrow struct or the
// new extended map-of-data without template errors.
func fieldFunc(name string, v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Struct:
		f := rv.FieldByName(name)
		if !f.IsValid() {
			return nil
		}
		return f.Interface()
	case reflect.Map:
		mv := rv.MapIndex(reflect.ValueOf(name))
		if !mv.IsValid() {
			return nil
		}
		return mv.Interface()
	}
	return nil
}

// ternFunc is a ternary helper: `{{ tern .Flag "yes" "no" }}`.
func ternFunc(cond bool, a, b any) any {
	if cond {
		return a
	}
	return b
}

// version returns the compiled-in Sparq version. Indirection keeps the
// render package free of an import cycle on internal/app; internal/app
// calls SetVersion at startup with the app.Version constant.
var (
	versionValue = "0.1.0-phase2"
)

func version() string { return versionValue }

// SetVersion overrides the value returned by the `version` FuncMap
// helper. Safe to call once from server setup.
func SetVersion(v string) {
	if v == "" {
		return
	}
	versionValue = v
}
