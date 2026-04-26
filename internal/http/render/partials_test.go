package render

import (
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// partialsTestDir is the on-disk path to the owned partials, resolved
// relative to this test file so `go test` can run from any working
// directory. We deliberately do not use render.go's `partialsDir` constant
// because that one is an embedded-FS path (assets/templates/partials),
// not an on-disk path.
const partialsTestDir = "../../../assets/templates/partials"

// stubIcon returns a deterministic marker string for a given icon name so
// partial tests can assert structural substrings without depending on the
// production IconFunc (which validates against the embedded manifest).
func stubIcon(name, class string) template.HTML {
	return template.HTML(
		`<svg data-stub-icon="` + name + `" class="` + class + `"></svg>`,
	)
}

// partialFuncs is the FuncMap the partials need to parse and execute during
// tests. Keep it minimal: only what partials actually call.
func partialFuncs() template.FuncMap {
	return template.FuncMap{
		"icon":  stubIcon,
		"field": fieldFunc,
	}
}

// loadPartial parses a single partial file with the stub FuncMap attached.
// It fails the test on any parse error so the caller can assume a usable
// template on return.
func loadPartial(t *testing.T, name string) *template.Template {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(partialsTestDir, name))
	if err != nil {
		t.Fatalf("read partial %s: %v", name, err)
	}
	if len(raw) == 0 {
		t.Fatalf("partial %s is empty", name)
	}
	tmpl, err := template.New(name).Funcs(partialFuncs()).Parse(string(raw))
	if err != nil {
		t.Fatalf("parse partial %s: %v", name, err)
	}
	return tmpl
}

// renderPartial executes the named definition on the supplied tmpl with the
// given data, returning the stringified output.
func renderPartial(t *testing.T, tmpl *template.Template, defName string, data any) string {
	t.Helper()
	var sb strings.Builder
	if err := tmpl.ExecuteTemplate(&sb, defName, data); err != nil {
		t.Fatalf("execute %s: %v", defName, err)
	}
	return sb.String()
}

// TestPartials is a single table-driven suite covering every partial Agent C
// owns. Each case loads the file, executes it with representative data, and
// asserts key substrings + absence of unescaped template tokens.
func TestPartials(t *testing.T) {
	type check struct {
		mustContain    []string
		mustNotContain []string
	}

	cases := []struct {
		name   string
		file   string
		defn   string
		data   any
		happy  check
		edge   any
		edgeCk check
	}{
		{
			name: "mode_pill linked DMR",
			file: "mode_pill.html",
			defn: "partials/mode_pill.html",
			data: struct {
				Mode  string
				State string
			}{"dmr", "linked"},
			happy: check{
				mustContain: []string{
					`class="mode-pill mode-dmr"`,
					`data-state="linked"`,
					`DMR`,
					`LINKED`,
					`data-stub-icon="activity"`,
					`data-stub-icon="link"`,
					`call-pulse`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge: struct {
				Mode  string
				State string
			}{"", ""},
			edgeCk: check{
				mustContain:    []string{`class="mode-pill"`},
				mustNotContain: []string{"{{", "}}", "mode-dmr"},
			},
		},
		{
			name: "status_pill ok",
			file: "status_pill.html",
			defn: "partials/status_pill.html",
			data: struct{ Label, State string }{"Healthy", "ok"},
			happy: check{
				mustContain: []string{
					`class="status-pill`,
					`data-state="ok"`,
					`Healthy`,
					`data-stub-icon="check-circle-2"`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge:   struct{ Label, State string }{"", ""},
			edgeCk: check{mustContain: []string{`class="status-pill`, `data-state=""`}, mustNotContain: []string{"{{", "}}"}},
		},
		{
			name: "active_call_card active",
			file: "active_call_card.html",
			defn: "partials/active_call_card.html",
			data: struct {
				Mode, Src, Dst, BER, RSSI, Duration string
				Active                              bool
			}{"dmr", "W1AW", "3100", "0.2%", "-72", "00:14", true},
			happy: check{
				mustContain: []string{
					`mode-bar-dmr`,
					`call-pulse`,
					`W1AW`,
					`3100`,
					`0.2%`,
					`-72`,
					`00:14`,
					`font-mono`,
				},
				mustNotContain: []string{"{{", "}}", "No active call"},
			},
			edge: struct {
				Mode, Src, Dst, BER, RSSI, Duration string
				Active                              bool
			}{"", "", "", "", "", "", false},
			edgeCk: check{
				mustContain:    []string{`No active call`},
				mustNotContain: []string{"{{", "}}", "call-pulse"},
			},
		},
		{
			name: "schema_field text required",
			file: "schema_field.html",
			defn: "partials/schema_field.html",
			data: struct {
				Name, Type, Value, Help, Widget string
				Enum                            []string
				Required                        bool
			}{"Callsign", "string", "W1AW", "Your station's callsign", "text", nil, true},
			happy: check{
				mustContain: []string{
					`for="field-Callsign"`,
					`name="Callsign"`,
					`value="W1AW"`,
					`text-danger`,
					`title="Your station&#39;s callsign"`,
					`data-stub-icon="help-circle"`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge: struct {
				Name, Type, Value, Help, Widget string
				Enum                            []string
				Required                        bool
			}{"", "", "", "", "", nil, false},
			edgeCk: check{mustContain: []string{`<input`}, mustNotContain: []string{"{{", "}}"}},
		},
		{
			name: "schema_field select",
			file: "schema_field.html",
			defn: "partials/schema_field.html",
			data: struct {
				Name, Type, Value, Help, Widget string
				Enum                            []string
				Required                        bool
			}{"Band", "enum", "VHF", "", "select", []string{"HF", "VHF", "UHF"}, false},
			happy: check{
				mustContain: []string{
					`<select`,
					`<option value="HF"`,
					`<option value="VHF" selected`,
					`<option value="UHF"`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge: struct {
				Name, Type, Value, Help, Widget string
				Enum                            []string
				Required                        bool
			}{"Band", "enum", "", "", "select", nil, false},
			edgeCk: check{mustContain: []string{`<select`}, mustNotContain: []string{"{{", "}}", "<option"}},
		},
		{
			name: "schema_field secret",
			file: "schema_field.html",
			defn: "partials/schema_field.html",
			data: struct {
				Name, Type, Value, Help, Widget string
				Enum                            []string
				Required                        bool
			}{"ApiKey", "string", "", "", "secret", nil, false},
			happy: check{
				mustContain: []string{
					`type="password"`,
					`x-data="{show:false}"`,
					`data-stub-icon="eye"`,
					`data-stub-icon="eye-off"`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge: struct {
				Name, Type, Value, Help, Widget string
				Enum                            []string
				Required                        bool
			}{"ApiKey", "string", "", "", "secret", nil, false},
			edgeCk: check{mustContain: []string{`type="password"`}, mustNotContain: []string{"{{", "}}"}},
		},
		{
			name: "diff_preview with changes",
			file: "diff_preview.html",
			defn: "partials/diff_preview.html",
			data: struct{ Before, After string }{"before text", "after text"},
			happy: check{
				mustContain: []string{
					`Current`,
					`Proposed`,
					`before text`,
					`after text`,
					`grid-cols-2`,
				},
				mustNotContain: []string{"{{", "}}", "No changes staged"},
			},
			edge: struct{ Before, After string }{"", ""},
			edgeCk: check{
				mustContain:    []string{`No changes staged`},
				mustNotContain: []string{"{{", "}}", `grid-cols-2`},
			},
		},
		{
			name: "log_line INFO with mode",
			file: "log_line.html",
			defn: "partials/log_line.html",
			data: struct{ Timestamp, Level, Text, Mode string }{
				"2026-04-17T12:00:00Z", "INFO", "MMDVMHost started", "dmr",
			},
			happy: check{
				mustContain: []string{
					`2026-04-17T12:00:00Z`,
					`INFO`,
					`MMDVMHost started`,
					`mode-bar-dmr`,
					`badge-info`,
					`font-mono`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge: struct{ Timestamp, Level, Text, Mode string }{"", "", "", ""},
			edgeCk: check{
				mustContain:    []string{`border-transparent`},
				mustNotContain: []string{"{{", "}}", "mode-bar-"},
			},
		},
		{
			name: "callsign_chip full",
			file: "callsign_chip.html",
			defn: "partials/callsign_chip.html",
			data: struct{ Callsign, Name, Country string }{"W1AW", "Hiram Percy Maxim", "US"},
			happy: check{
				mustContain: []string{
					`W1AW`,
					`Hiram Percy Maxim`,
					`font-mono`,
					`data-country="US"`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge: struct{ Callsign, Name, Country string }{"W1AW", "", ""},
			edgeCk: check{
				mustContain:    []string{`W1AW`, `font-mono`},
				mustNotContain: []string{"{{", "}}", `data-country`},
			},
		},
		{
			name: "_empty with action",
			file: "_empty.html",
			defn: "partials/_empty.html",
			data: struct {
				Icon, Title, Subtitle, ActionLabel, ActionHref string
			}{"radio-tower", "No hotspots found", "Wire up a modem to get started.", "Open setup", "/setup"},
			happy: check{
				mustContain: []string{
					`data-stub-icon="radio-tower"`,
					`No hotspots found`,
					`Wire up a modem`,
					`Open setup`,
					`href="/setup"`,
					`btn-primary`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge: struct {
				Icon, Title, Subtitle, ActionLabel, ActionHref string
			}{"", "", "", "", ""},
			edgeCk: check{
				mustContain:    []string{`data-stub-icon="info"`},
				mustNotContain: []string{"{{", "}}", `href=`},
			},
		},
		{
			name:  "_loading card default",
			file:  "_loading.html",
			defn:  "partials/_loading.html",
			data:  struct{ Variant string }{""},
			happy: check{mustContain: []string{`skeleton`, `aria-busy="true"`}, mustNotContain: []string{"{{", "}}"}},
			edge:  struct{ Variant string }{"full"},
			edgeCk: check{
				mustContain:    []string{`skeleton`, `w-5/6`},
				mustNotContain: []string{"{{", "}}"},
			},
		},
		{
			name: "_error with details and retry",
			file: "_error.html",
			defn: "partials/_error.html",
			data: struct{ Title, Message, Details, RetryHref string }{
				"Save failed",
				"Could not write configuration.",
				"permission denied: /etc/mmdvmhost",
				"/config/dmr",
			},
			happy: check{
				mustContain: []string{
					`alert-error`,
					`Save failed`,
					`Could not write configuration.`,
					`permission denied`,
					`Why did this happen?`,
					`/config/dmr`,
					`data-stub-icon="x-circle"`,
					`data-stub-icon="refresh-cw"`,
				},
				mustNotContain: []string{"{{", "}}"},
			},
			edge: struct{ Title, Message, Details, RetryHref string }{"", "", "", ""},
			edgeCk: check{
				mustContain:    []string{`alert-error`, `data-stub-icon="x-circle"`},
				mustNotContain: []string{"{{", "}}", `Why did this happen?`, `Retry`},
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name+"/happy", func(t *testing.T) {
			tmpl := loadPartial(t, tc.file)
			out := renderPartial(t, tmpl, tc.defn, tc.data)
			assertCheck(t, out, tc.happy)
		})
		t.Run(tc.name+"/edge", func(t *testing.T) {
			tmpl := loadPartial(t, tc.file)
			out := renderPartial(t, tmpl, tc.defn, tc.edge)
			assertCheck(t, out, tc.edgeCk)
		})
	}
}

func assertCheck(t *testing.T, out string, c struct {
	mustContain    []string
	mustNotContain []string
}) {
	t.Helper()
	for _, s := range c.mustContain {
		if !strings.Contains(out, s) {
			t.Errorf("output missing %q\n--- output ---\n%s", s, out)
		}
	}
	for _, s := range c.mustNotContain {
		if strings.Contains(out, s) {
			t.Errorf("output unexpectedly contains %q\n--- output ---\n%s", s, out)
		}
	}
}

// TestPartialsFilesPresent ensures each owned partial exists and is non-empty.
// The orchestrator relies on this check when validating Phase 2 Wave 2.
func TestPartialsFilesPresent(t *testing.T) {
	owned := []string{
		"mode_pill.html",
		"active_call_card.html",
		"status_pill.html",
		"schema_field.html",
		"diff_preview.html",
		"log_line.html",
		"callsign_chip.html",
		"_empty.html",
		"_loading.html",
		"_error.html",
	}
	for _, name := range owned {
		info, err := os.Stat(filepath.Join(partialsTestDir, name))
		if err != nil {
			t.Errorf("missing partial %s: %v", name, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("partial %s is empty", name)
		}
	}
}
