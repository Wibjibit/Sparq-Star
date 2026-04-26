package schema

type FieldType string

const (
	TypeString FieldType = "string"
	TypeInt    FieldType = "int"
	TypeFloat  FieldType = "float"
	TypeBool   FieldType = "bool"
	TypeEnum   FieldType = "enum"
)

type Widget string

const (
	WidgetText      Widget = "text"
	WidgetNumber    Widget = "number"
	WidgetFrequency Widget = "frequency"
	WidgetPort      Widget = "port"
	WidgetHost      Widget = "host"
	WidgetSecret    Widget = "secret"
	WidgetPath      Widget = "path"
	WidgetToggle    Widget = "toggle"
	WidgetSelect    Widget = "select"
	WidgetURL       Widget = "url"
)

type RestartStrategy string

const (
	RestartNone   RestartStrategy = "none"
	RestartDaemon RestartStrategy = "daemon"
	RestartGroup  RestartStrategy = "group"
	RestartAll    RestartStrategy = "all"
)

type FieldDescriptor struct {
	Name     string      // INI key name within section, snake_case
	INIKey   string      // raw INI key (PascalCase, etc.)
	Section  string      // INI section name (canonical, no brackets)
	Label    string      // UI label
	Type     FieldType
	Widget   Widget
	Help     string
	Pattern  string      // regex (client-side validation)
	Min      *float64
	Max      *float64
	Enum     []string
	Unit     string      // "Hz", "W", "ms", "%", "m"
	Shared   string      // cascade alias: "callsign", "dmr_id", "modem_port", "log_path", "aprs_passcode"
	Simple   bool        // true = Basic tab; false = Advanced tab
	Required bool
	Secret   bool        // redact in diff/audit
	Value    interface{} // current value (set at render time, not in static descriptor)
	Error    string      // populated only on validation failure
}

type SectionDescriptor struct {
	Name   string // canonical INI section name
	Label  string
	Fields []FieldDescriptor
}

type DaemonDescriptor struct {
	Name     string          // "mmdvmhost", "dmrgateway", ...
	Label    string          // human display: "MMDVMHost"
	INIPath  string          // canonical absolute path: "/etc/mmdvmhost"
	Restart  RestartStrategy // default restart strategy on write
	Sections []SectionDescriptor
}

type Daemon interface {
	Descriptor() DaemonDescriptor
}
