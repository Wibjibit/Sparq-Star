package schema

// Tag spec for the `sparq:"…"` struct tag, used by daemon schema structs in
// this package. Agent D's form.go reflection walker is the canonical parser;
// these constants exist so daemon authors and the parser stay in sync.
//
// Format: `sparq:"<mode>,key=value,key=value,…"`
// where <mode> is the first comma-separated token and is either "simple" or
// "advanced". Subsequent tokens are key=value pairs. Values may contain ','
// only if the entire value is wrapped in single quotes (form.go handles).
//
// Example:
//   Callsign string `ini:"General.Callsign" sparq:"simple,label=Callsign,help=Your amateur callsign,pattern=^[A-Z0-9]{3,10}$,shared=callsign,required=true"`
//   Power    int    `ini:"Info.Power"        sparq:"advanced,label=Power,widget=number,min=1,max=100,unit=W"`
//
// Recognised keys:
//   label    — UI label (defaults to Go field name)
//   help     — tooltip / hint text
//   widget   — one of the Widget constants in types.go (defaults inferred from Go type)
//   min      — numeric minimum
//   max      — numeric maximum
//   enum     — pipe-separated list, e.g. enum=Icom|Kenwood
//   pattern  — client-side regex
//   shared   — cascade alias (see types.go)
//   unit     — display unit suffix
//   required — "true" makes the field required
//   secret   — "true" marks the field for redaction in diff/audit
//
// The `ini:"Section.Key"` companion tag carries the INI binding. The struct
// field name (snake_case'd) is the canonical FieldDescriptor.Name; the bare
// INI key is FieldDescriptor.INIKey.

const (
	TagSparq = "sparq"
	TagINI   = "ini"

	ModeSimple   = "simple"
	ModeAdvanced = "advanced"

	KeyLabel    = "label"
	KeyHelp     = "help"
	KeyWidget   = "widget"
	KeyMin      = "min"
	KeyMax      = "max"
	KeyEnum     = "enum"
	KeyPattern  = "pattern"
	KeyShared   = "shared"
	KeyUnit     = "unit"
	KeyRequired = "required"
	KeySecret   = "secret"
)
