package schema

import (
	"strings"
	"testing"
)

func TestParseSparqTag(t *testing.T) {
	tests := []struct {
		name    string
		tag     string
		wantErr bool
		check   func(*testing.T, Tag)
	}{
		{
			name: "empty defaults to advanced",
			tag:  "",
			check: func(t *testing.T, g Tag) {
				if g.Mode != ModeAdvanced {
					t.Errorf("Mode=%q want advanced", g.Mode)
				}
			},
		},
		{
			name: "simple mode",
			tag:  "simple",
			check: func(t *testing.T, g Tag) {
				if g.Mode != ModeSimple {
					t.Errorf("Mode=%q", g.Mode)
				}
			},
		},
		{
			name: "advanced mode explicit",
			tag:  "advanced,label=Foo",
			check: func(t *testing.T, g Tag) {
				if g.Mode != ModeAdvanced || g.Label != "Foo" {
					t.Errorf("got %+v", g)
				}
			},
		},
		{
			name: "widget + min + max + unit",
			tag:  "simple,widget=number,min=1,max=100,unit=W",
			check: func(t *testing.T, g Tag) {
				if g.Widget != WidgetNumber || g.Min == nil || *g.Min != 1 || g.Max == nil || *g.Max != 100 || g.Unit != "W" {
					t.Errorf("got %+v", g)
				}
			},
		},
		{
			name: "enum parsing",
			tag:  "simple,enum=foo|bar|baz",
			check: func(t *testing.T, g Tag) {
				if len(g.Enum) != 3 || g.Enum[0] != "foo" || g.Enum[2] != "baz" {
					t.Errorf("Enum=%v", g.Enum)
				}
			},
		},
		{
			name: "single-quoted label with comma",
			tag:  "simple,label='Hello, world',help=more",
			check: func(t *testing.T, g Tag) {
				if g.Label != "Hello, world" {
					t.Errorf("Label=%q", g.Label)
				}
				if g.Help != "more" {
					t.Errorf("Help=%q", g.Help)
				}
			},
		},
		{
			name: "required + secret + pattern + shared",
			tag:  "simple,required=true,secret=true,pattern=^[A-Z]+$,shared=callsign",
			check: func(t *testing.T, g Tag) {
				if !g.Required || !g.Secret || g.Pattern != "^[A-Z]+$" || g.Shared != "callsign" {
					t.Errorf("got %+v", g)
				}
			},
		},
		{
			name:    "unknown key errors",
			tag:     "simple,bogus=1",
			wantErr: true,
		},
		{
			name:    "bad min",
			tag:     "simple,min=nope",
			wantErr: true,
		},
		{
			name:    "unknown mode with no = errors",
			tag:     "frobnicate",
			wantErr: true,
		},
		{
			name:    "unterminated quote errors",
			tag:     "simple,label='oops",
			wantErr: true,
		},
		{
			name:    "malformed no-equals token",
			tag:     "simple,label",
			wantErr: true,
		},
		{
			name: "tag without mode prefix is allowed",
			tag:  "label=Foo",
			check: func(t *testing.T, g Tag) {
				if g.Mode != ModeAdvanced || g.Label != "Foo" {
					t.Errorf("got %+v", g)
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseSparqTag(tc.tag)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("want error, got nil; tag=%+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.check != nil {
				tc.check(t, got)
			}
		})
	}
}

func TestDescribeStruct_Widgets(t *testing.T) {
	type S struct {
		Enabled  bool    `ini:"General.Enabled"  sparq:"simple,label=Enabled"`
		Count    int     `ini:"General.Count"    sparq:"advanced"`
		Ratio    float64 `ini:"General.Ratio"    sparq:"advanced"`
		Callsign string  `ini:"General.Callsign" sparq:"simple,label=Callsign,shared=callsign,required=true"`
		Mode     string  `ini:"General.Mode"     sparq:"simple,enum=DMR|YSF|P25"`
	}
	secs, err := DescribeStruct(S{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(secs) != 1 || secs[0].Name != "General" {
		t.Fatalf("want 1 General section; got %+v", secs)
	}
	fields := secs[0].Fields
	if len(fields) != 5 {
		t.Fatalf("want 5 fields got %d", len(fields))
	}
	cases := map[string]struct {
		wantType   FieldType
		wantWidget Widget
		wantSimple bool
	}{
		"enabled":  {TypeBool, WidgetToggle, true},
		"count":    {TypeInt, WidgetNumber, false},
		"ratio":    {TypeFloat, WidgetNumber, false},
		"callsign": {TypeString, WidgetText, true},
		"mode":     {TypeEnum, WidgetSelect, true},
	}
	for _, f := range fields {
		c, ok := cases[f.Name]
		if !ok {
			t.Errorf("unexpected field %q", f.Name)
			continue
		}
		if f.Type != c.wantType {
			t.Errorf("%s: Type=%q want %q", f.Name, f.Type, c.wantType)
		}
		if f.Widget != c.wantWidget {
			t.Errorf("%s: Widget=%q want %q", f.Name, f.Widget, c.wantWidget)
		}
		if f.Simple != c.wantSimple {
			t.Errorf("%s: Simple=%v want %v", f.Name, f.Simple, c.wantSimple)
		}
	}
}

func TestDescribeStruct_AutoSecret(t *testing.T) {
	type S struct {
		Password string `ini:"A.Password" sparq:"simple,label=Password"`
		AuthKey  string `ini:"A.AuthKey"  sparq:"simple,label=AuthKey"`
		PSK      string `ini:"A.PSK"      sparq:"simple"`
		APIKey   string `ini:"A.APIKey"   sparq:"simple"`
		Benign   string `ini:"A.Benign"   sparq:"simple"`
	}
	secs, err := DescribeStruct(S{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	want := map[string]bool{"password": true, "auth_key": true, "psk": true, "api_key": true, "benign": false}
	for _, f := range secs[0].Fields {
		if f.Secret != want[f.Name] {
			t.Errorf("%s: Secret=%v want %v", f.Name, f.Secret, want[f.Name])
		}
	}
}

func TestDescribeStruct_MultipleSections(t *testing.T) {
	type S struct {
		A string `ini:"One.A"`
		B string `ini:"Two.B"`
		C string `ini:"One.C"`
	}
	secs, err := DescribeStruct(S{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(secs) != 2 {
		t.Fatalf("want 2 sections got %d", len(secs))
	}
	if secs[0].Name != "One" || len(secs[0].Fields) != 2 {
		t.Errorf("section One: %+v", secs[0])
	}
	if secs[1].Name != "Two" || len(secs[1].Fields) != 1 {
		t.Errorf("section Two: %+v", secs[1])
	}
}

func TestDescribeStruct_SkipsFieldsWithoutINI(t *testing.T) {
	type S struct {
		A string `ini:"Sec.A"`
		B string // no tag, skipped
	}
	secs, err := DescribeStruct(S{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(secs[0].Fields) != 1 {
		t.Fatalf("want 1 field got %d", len(secs[0].Fields))
	}
}

func TestDescribeStruct_ErrorsOnBadINI(t *testing.T) {
	type S struct {
		A string `ini:"NoDot"`
	}
	if _, err := DescribeStruct(S{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestDescribeStruct_PointerOK(t *testing.T) {
	type S struct {
		A string `ini:"Sec.A"`
	}
	s := &S{}
	secs, err := DescribeStruct(s)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(secs) != 1 {
		t.Fatalf("want 1 section")
	}
}

func TestDescribeStruct_NonStructErrors(t *testing.T) {
	if _, err := DescribeStruct(42); err == nil {
		t.Fatal("expected error")
	}
	if _, err := DescribeStruct(nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestSnakeCase(t *testing.T) {
	cases := map[string]string{
		"Foo":          "foo",
		"FooBar":       "foo_bar",
		"HTTPServer":   "http_server",
		"APIKey":       "api_key",
		"XMLParser":    "xml_parser",
		"RXFrequency":  "rx_frequency",
		"A":            "a",
		"Password":     "password",
		"LogFilePath":  "log_file_path",
	}
	for in, want := range cases {
		if got := snakeCase(in); got != want {
			t.Errorf("snakeCase(%q)=%q want %q", in, got, want)
		}
	}
}

func TestDescribeStruct_SharedFieldPreserved(t *testing.T) {
	type S struct {
		Cs string `ini:"G.Callsign" sparq:"simple,shared=callsign,required=true"`
	}
	secs, _ := DescribeStruct(S{})
	f := secs[0].Fields[0]
	if f.Shared != "callsign" || !f.Required {
		t.Errorf("got %+v", f)
	}
	if !strings.EqualFold(f.Section, "G") {
		t.Errorf("Section=%q", f.Section)
	}
}
