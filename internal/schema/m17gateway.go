package schema

type M17Gateway struct {
	Callsign   string `ini:"General.Callsign"   sparq:"simple,label=Callsign,help=Your amateur callsign,pattern=^[A-Z0-9/-]{3,10}$,shared=callsign,required=true"`
	Suffix     string `ini:"General.Suffix"     sparq:"advanced,label=Suffix,pattern=^[A-Z0-9]?$"`
	RptAddress string `ini:"General.RptAddress" sparq:"advanced,label=Repeater Address,widget=host"`
	RptPort    int    `ini:"General.RptPort"    sparq:"advanced,label=Repeater Port,widget=port,min=1,max=65535"`
	LocalPort  int    `ini:"General.LocalPort"  sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`
	Daemon     int    `ini:"General.Daemon"     sparq:"advanced,label=Run as Daemon,widget=toggle,min=0,max=1"`

	RXFrequency int     `ini:"Info.RXFrequency" sparq:"simple,label=RX Frequency,widget=frequency,unit=Hz"`
	TXFrequency int     `ini:"Info.TXFrequency" sparq:"simple,label=TX Frequency,widget=frequency,unit=Hz"`
	Power       int     `ini:"Info.Power"       sparq:"simple,label=Power,widget=number,min=0,max=100,unit=W"`
	Latitude    float64 `ini:"Info.Latitude"    sparq:"simple,label=Latitude,widget=number,min=-90,max=90"`
	Longitude   float64 `ini:"Info.Longitude"   sparq:"simple,label=Longitude,widget=number,min=-180,max=180"`
	Height      int     `ini:"Info.Height"      sparq:"simple,label=Antenna Height,widget=number,unit=m"`
	Name        string  `ini:"Info.Name"        sparq:"simple,label=Location Name"`
	Description string  `ini:"Info.Description" sparq:"simple,label=Description"`
	URL         string  `ini:"Info.URL"         sparq:"advanced,label=URL,widget=url"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Console Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Filename Root"`

	VoiceEnabled   int    `ini:"Voice.Enabled"   sparq:"advanced,label=Voice Announcements,widget=toggle,min=0,max=1"`
	VoiceLanguage  string `ini:"Voice.Language"  sparq:"advanced,label=Voice Language"`
	VoiceDirectory string `ini:"Voice.Directory" sparq:"advanced,label=Voice Audio Directory,widget=path"`

	APRSEnable      int    `ini:"APRS.Enable"      sparq:"advanced,label=APRS Enable,widget=toggle,min=0,max=1"`
	APRSAddress     string `ini:"APRS.Address"     sparq:"advanced,label=APRS Gateway Address,widget=host"`
	APRSPort        int    `ini:"APRS.Port"        sparq:"advanced,label=APRS Gateway Port,widget=port,min=1,max=65535"`
	APRSSuffix      string `ini:"APRS.Suffix"      sparq:"advanced,label=APRS Suffix,pattern=^[A-Z0-9]?$"`
	APRSDescription string `ini:"APRS.Description" sparq:"advanced,label=APRS Description"`

	NetworkPort       int    `ini:"Network.Port"       sparq:"advanced,label=Network Port,widget=port,min=1,max=65535"`
	NetworkHostsFile1 string `ini:"Network.HostsFile1" sparq:"advanced,label=Hosts File,widget=path"`
	NetworkStartup    string `ini:"Network.Startup"    sparq:"simple,label=Startup Reflector,help=Reflector joined at startup (e.g. M17-M17_C)"`
	NetworkHangTime   int    `ini:"Network.HangTime"   sparq:"advanced,label=Hang Time,widget=number,unit=ms"`
	NetworkDebug      int    `ini:"Network.Debug"      sparq:"advanced,label=Network Debug,widget=toggle,min=0,max=1"`

	RemoteCommandsEnable int `ini:"Remote Commands.Enable" sparq:"advanced,label=Remote Commands Enable,widget=toggle,min=0,max=1"`
	RemoteCommandsPort   int `ini:"Remote Commands.Port"   sparq:"advanced,label=Remote Commands Port,widget=port,min=1,max=65535"`
}

func (M17Gateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "m17gateway",
		Label:   "M17Gateway",
		INIPath: "/etc/m17gateway",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{
				Name: "General", Label: "General",
				Fields: []FieldDescriptor{
					{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign", Simple: true, Required: true},
					{Name: "suffix", INIKey: "Suffix", Section: "General", Label: "Suffix", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9]?$"},
					{Name: "rpt_address", INIKey: "RptAddress", Section: "General", Label: "Repeater Address", Type: TypeString, Widget: WidgetHost},
					{Name: "rpt_port", INIKey: "RptPort", Section: "General", Label: "Repeater Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "local_port", INIKey: "LocalPort", Section: "General", Label: "Local Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "daemon", INIKey: "Daemon", Section: "General", Label: "Run as Daemon", Type: TypeBool, Widget: WidgetToggle},
				},
			},
			{
				Name: "Info", Label: "Info",
				Fields: []FieldDescriptor{
					{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz", Simple: true},
					{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz", Simple: true},
					{Name: "power", INIKey: "Power", Section: "Info", Label: "Power", Type: TypeInt, Widget: WidgetNumber, Unit: "W", Simple: true},
					{Name: "latitude", INIKey: "Latitude", Section: "Info", Label: "Latitude", Type: TypeFloat, Widget: WidgetNumber, Simple: true},
					{Name: "longitude", INIKey: "Longitude", Section: "Info", Label: "Longitude", Type: TypeFloat, Widget: WidgetNumber, Simple: true},
					{Name: "height", INIKey: "Height", Section: "Info", Label: "Antenna Height", Type: TypeInt, Widget: WidgetNumber, Unit: "m", Simple: true},
					{Name: "name", INIKey: "Name", Section: "Info", Label: "Location Name", Type: TypeString, Widget: WidgetText, Simple: true},
					{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText, Simple: true},
					{Name: "url", INIKey: "URL", Section: "Info", Label: "URL", Type: TypeString, Widget: WidgetURL},
				},
			},
			{
				Name: "Log", Label: "Log",
				Fields: []FieldDescriptor{
					{Name: "log_display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Console Log Level", Type: TypeInt, Widget: WidgetNumber},
					{Name: "log_file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber},
					{Name: "log_file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
					{Name: "log_file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Filename Root", Type: TypeString, Widget: WidgetText},
				},
			},
			{
				Name: "Voice", Label: "Voice",
				Fields: []FieldDescriptor{
					{Name: "voice_enabled", INIKey: "Enabled", Section: "Voice", Label: "Voice Announcements", Type: TypeBool, Widget: WidgetToggle},
					{Name: "voice_language", INIKey: "Language", Section: "Voice", Label: "Voice Language", Type: TypeString, Widget: WidgetText},
					{Name: "voice_directory", INIKey: "Directory", Section: "Voice", Label: "Voice Audio Directory", Type: TypeString, Widget: WidgetPath},
				},
			},
			{
				Name: "APRS", Label: "APRS",
				Fields: []FieldDescriptor{
					{Name: "aprs_enable", INIKey: "Enable", Section: "APRS", Label: "APRS Enable", Type: TypeBool, Widget: WidgetToggle},
					{Name: "aprs_address", INIKey: "Address", Section: "APRS", Label: "APRS Gateway Address", Type: TypeString, Widget: WidgetHost},
					{Name: "aprs_port", INIKey: "Port", Section: "APRS", Label: "APRS Gateway Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "aprs_suffix", INIKey: "Suffix", Section: "APRS", Label: "APRS Suffix", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9]?$"},
					{Name: "aprs_description", INIKey: "Description", Section: "APRS", Label: "APRS Description", Type: TypeString, Widget: WidgetText},
				},
			},
			{
				Name: "Network", Label: "Network",
				Fields: []FieldDescriptor{
					{Name: "network_port", INIKey: "Port", Section: "Network", Label: "Network Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "network_hosts_file1", INIKey: "HostsFile1", Section: "Network", Label: "Hosts File", Type: TypeString, Widget: WidgetPath},
					{Name: "network_startup", INIKey: "Startup", Section: "Network", Label: "Startup Reflector", Type: TypeString, Widget: WidgetText, Simple: true},
					{Name: "network_hang_time", INIKey: "HangTime", Section: "Network", Label: "Hang Time", Type: TypeInt, Widget: WidgetNumber, Unit: "ms"},
					{Name: "network_debug", INIKey: "Debug", Section: "Network", Label: "Network Debug", Type: TypeBool, Widget: WidgetToggle},
				},
			},
			{
				Name: "Remote Commands", Label: "Remote Commands",
				Fields: []FieldDescriptor{
					{Name: "remote_commands_enable", INIKey: "Enable", Section: "Remote Commands", Label: "Remote Commands Enable", Type: TypeBool, Widget: WidgetToggle},
					{Name: "remote_commands_port", INIKey: "Port", Section: "Remote Commands", Label: "Remote Commands Port", Type: TypeInt, Widget: WidgetPort},
				},
			},
		},
	}
}

func init() { Register(M17Gateway{}) }
