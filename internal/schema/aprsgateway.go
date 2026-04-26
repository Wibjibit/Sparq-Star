package schema

type APRSGateway struct {
	Callsign    string `ini:"General.Callsign"       sparq:"simple,label=Callsign,help=Your amateur callsign used to authenticate with the APRS-IS network,pattern=^[A-Z0-9/-]{3,10}$,shared=callsign,required=true"`
	Daemon      int    `ini:"General.Daemon"         sparq:"advanced,label=Run as Daemon,widget=toggle,min=0,max=1"`
	Debug       int    `ini:"General.Debug"          sparq:"advanced,label=Debug,widget=toggle,min=0,max=1"`
	Server      string `ini:"APRS-IS.Server"         sparq:"simple,label=APRS-IS Server,help=Hostname of an APRS-IS rotate/core server,widget=host,required=true"`
	Port        int    `ini:"APRS-IS.Port"           sparq:"simple,label=APRS-IS Port,widget=port,min=1,max=65535"`
	Password    string `ini:"APRS-IS.Password"       sparq:"simple,label=APRS-IS Passcode,help=Callsign-derived numeric passcode,widget=secret,secret=true,shared=aprs_passcode,pattern=^[0-9]{1,6}$"`
	Suffix      string `ini:"APRS-IS.Suffix"         sparq:"advanced,label=Suffix,help=Single character APRS SSID suffix appended to callsign,pattern=^[A-Z0-9]?$"`
	Description string `ini:"APRS-IS.Description"    sparq:"advanced,label=APRS-IS Description"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Console Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Filename Root"`

	NetworkAddress string `ini:"Network.Address" sparq:"advanced,label=Loopback Address,widget=host"`
	NetworkPort    int    `ini:"Network.Port"    sparq:"advanced,label=Local UDP Port,widget=port,min=1,max=65535"`

	Enabled int `ini:"Enabled.Enabled" sparq:"simple,label=Enabled,widget=toggle,min=0,max=1"`
}

func (APRSGateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "aprsgateway",
		Label:   "APRSGateway",
		INIPath: "/etc/aprsgateway",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{
				Name:  "General",
				Label: "General",
				Fields: []FieldDescriptor{
					{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign", Simple: true, Required: true},
					{Name: "daemon", INIKey: "Daemon", Section: "General", Label: "Run as Daemon", Type: TypeBool, Widget: WidgetToggle},
					{Name: "debug", INIKey: "Debug", Section: "General", Label: "Debug", Type: TypeBool, Widget: WidgetToggle},
				},
			},
			{
				Name:  "APRS-IS",
				Label: "APRS-IS",
				Fields: []FieldDescriptor{
					{Name: "server", INIKey: "Server", Section: "APRS-IS", Label: "APRS-IS Server", Type: TypeString, Widget: WidgetHost, Simple: true, Required: true},
					{Name: "port", INIKey: "Port", Section: "APRS-IS", Label: "APRS-IS Port", Type: TypeInt, Widget: WidgetPort, Simple: true},
					{Name: "password", INIKey: "Password", Section: "APRS-IS", Label: "APRS-IS Passcode", Type: TypeString, Widget: WidgetSecret, Pattern: "^[0-9]{1,6}$", Shared: "aprs_passcode", Simple: true, Secret: true},
					{Name: "suffix", INIKey: "Suffix", Section: "APRS-IS", Label: "Suffix", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9]?$"},
					{Name: "description", INIKey: "Description", Section: "APRS-IS", Label: "APRS-IS Description", Type: TypeString, Widget: WidgetText},
				},
			},
			{
				Name:  "Log",
				Label: "Log",
				Fields: []FieldDescriptor{
					{Name: "log_display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Console Log Level", Type: TypeInt, Widget: WidgetNumber},
					{Name: "log_file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber},
					{Name: "log_file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
					{Name: "log_file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Filename Root", Type: TypeString, Widget: WidgetText},
				},
			},
			{
				Name:  "Network",
				Label: "Network",
				Fields: []FieldDescriptor{
					{Name: "network_address", INIKey: "Address", Section: "Network", Label: "Loopback Address", Type: TypeString, Widget: WidgetHost},
					{Name: "network_port", INIKey: "Port", Section: "Network", Label: "Local UDP Port", Type: TypeInt, Widget: WidgetPort},
				},
			},
			{
				Name:  "Enabled",
				Label: "Enabled",
				Fields: []FieldDescriptor{
					{Name: "enabled", INIKey: "Enabled", Section: "Enabled", Label: "Enabled", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				},
			},
		},
	}
}

func init() { Register(APRSGateway{}) }
