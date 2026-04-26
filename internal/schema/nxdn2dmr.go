package schema

type NXDN2DMR struct {
	RXFrequency int     `ini:"Info.RXFrequency" sparq:"advanced,label=RX Frequency,widget=frequency,unit=Hz"`
	TXFrequency int     `ini:"Info.TXFrequency" sparq:"advanced,label=TX Frequency,widget=frequency,unit=Hz"`
	Power       int     `ini:"Info.Power"       sparq:"advanced,label=Power,widget=number,min=1,max=100,unit=W"`
	Latitude    float64 `ini:"Info.Latitude"   sparq:"advanced,label=Latitude"`
	Longitude   float64 `ini:"Info.Longitude"  sparq:"advanced,label=Longitude"`
	Height      int     `ini:"Info.Height"      sparq:"advanced,label=Height,unit=m"`
	Location    string  `ini:"Info.Location"    sparq:"advanced,label=Location"`
	Description string  `ini:"Info.Description" sparq:"advanced,label=Description"`
	URL         string  `ini:"Info.URL"         sparq:"advanced,label=URL,widget=url"`

	NXDNCallsign     string `ini:"NXDN Network.Callsign"     sparq:"simple,label=Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$,required=true"`
	NXDNTG           int    `ini:"NXDN Network.TG"           sparq:"simple,label=NXDN Talkgroup,widget=number"`
	NXDNDstAddress   string `ini:"NXDN Network.DstAddress"   sparq:"advanced,label=Destination Address,widget=host"`
	NXDNDstPort      int    `ini:"NXDN Network.DstPort"      sparq:"advanced,label=Destination Port,widget=port,min=1,max=65535"`
	NXDNLocalAddress string `ini:"NXDN Network.LocalAddress" sparq:"advanced,label=Local Address,widget=host"`
	NXDNLocalPort    int    `ini:"NXDN Network.LocalPort"    sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`
	NXDNDefaultID    int    `ini:"NXDN Network.DefaultID"    sparq:"advanced,label=Default NXDN ID,widget=number"`
	NXDNDaemon       int    `ini:"NXDN Network.Daemon"       sparq:"advanced,label=Run as Daemon,widget=toggle,min=0,max=1"`

	DMRId         int    `ini:"DMR Network.Id"           sparq:"simple,label=DMR ID,widget=number,shared=dmr_id,required=true"`
	DMRStartupDst int    `ini:"DMR Network.StartupDstId" sparq:"simple,label=Startup Destination ID,widget=number"`
	DMRStartupPC  int    `ini:"DMR Network.StartupPC"    sparq:"advanced,label=Startup Private Call,widget=toggle,min=0,max=1"`
	DMRAddress    string `ini:"DMR Network.Address"      sparq:"simple,label=DMR Server Address,widget=host"`
	DMRPort       int    `ini:"DMR Network.Port"         sparq:"simple,label=DMR Server Port,widget=port,min=1,max=65535"`
	DMRJitter     int    `ini:"DMR Network.Jitter"       sparq:"advanced,label=Jitter Buffer,unit=ms"`
	DMRPassword   string `ini:"DMR Network.Password"     sparq:"simple,label=DMR Password,widget=secret,secret=true"`
	DMRDebug      int    `ini:"DMR Network.Debug"        sparq:"advanced,label=Debug,widget=toggle,min=0,max=1"`

	DMRIdFile string `ini:"DMR Id Lookup.File" sparq:"advanced,label=DMR ID File,widget=path"`
	DMRIdTime int    `ini:"DMR Id Lookup.Time" sparq:"advanced,label=DMR ID Reload,unit=h"`

	NXDNIdFile string `ini:"NXDN Id Lookup.File" sparq:"advanced,label=NXDN ID File,widget=path"`
	NXDNIdTime int    `ini:"NXDN Id Lookup.Time" sparq:"advanced,label=NXDN ID Reload,unit=h"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Console Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Filename Root"`

	Enabled int `ini:"Enabled.Enabled" sparq:"simple,label=Enabled,widget=toggle,min=0,max=1"`
}

func (NXDN2DMR) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "nxdn2dmr",
		Label:   "NXDN2DMR",
		INIPath: "/etc/nxdn2dmr",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "Info", Label: "Info", Fields: []FieldDescriptor{
				{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
				{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
				{Name: "power", INIKey: "Power", Section: "Info", Label: "Power", Type: TypeInt, Widget: WidgetNumber, Unit: "W"},
				{Name: "latitude", INIKey: "Latitude", Section: "Info", Label: "Latitude", Type: TypeFloat, Widget: WidgetText},
				{Name: "longitude", INIKey: "Longitude", Section: "Info", Label: "Longitude", Type: TypeFloat, Widget: WidgetText},
				{Name: "height", INIKey: "Height", Section: "Info", Label: "Height", Type: TypeInt, Widget: WidgetNumber, Unit: "m"},
				{Name: "location", INIKey: "Location", Section: "Info", Label: "Location", Type: TypeString, Widget: WidgetText},
				{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText},
				{Name: "url", INIKey: "URL", Section: "Info", Label: "URL", Type: TypeString, Widget: WidgetURL},
			}},
			{Name: "NXDN Network", Label: "NXDN Network", Fields: []FieldDescriptor{
				{Name: "nxdn_callsign", INIKey: "Callsign", Section: "NXDN Network", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign", Simple: true, Required: true},
				{Name: "nxdn_tg", INIKey: "TG", Section: "NXDN Network", Label: "NXDN Talkgroup", Type: TypeInt, Widget: WidgetNumber, Simple: true},
				{Name: "nxdn_dst_address", INIKey: "DstAddress", Section: "NXDN Network", Label: "Destination Address", Type: TypeString, Widget: WidgetHost},
				{Name: "nxdn_dst_port", INIKey: "DstPort", Section: "NXDN Network", Label: "Destination Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "nxdn_local_address", INIKey: "LocalAddress", Section: "NXDN Network", Label: "Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "nxdn_local_port", INIKey: "LocalPort", Section: "NXDN Network", Label: "Local Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "nxdn_default_id", INIKey: "DefaultID", Section: "NXDN Network", Label: "Default NXDN ID", Type: TypeInt, Widget: WidgetNumber},
				{Name: "nxdn_daemon", INIKey: "Daemon", Section: "NXDN Network", Label: "Run as Daemon", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "DMR Network", Label: "DMR Network", Fields: []FieldDescriptor{
				{Name: "dmr_id", INIKey: "Id", Section: "DMR Network", Label: "DMR ID", Type: TypeInt, Widget: WidgetNumber, Shared: "dmr_id", Simple: true, Required: true},
				{Name: "dmr_startup_dst", INIKey: "StartupDstId", Section: "DMR Network", Label: "Startup Destination ID", Type: TypeInt, Widget: WidgetNumber, Simple: true},
				{Name: "dmr_startup_pc", INIKey: "StartupPC", Section: "DMR Network", Label: "Startup Private Call", Type: TypeBool, Widget: WidgetToggle},
				{Name: "dmr_address", INIKey: "Address", Section: "DMR Network", Label: "DMR Server Address", Type: TypeString, Widget: WidgetHost, Simple: true},
				{Name: "dmr_port", INIKey: "Port", Section: "DMR Network", Label: "DMR Server Port", Type: TypeInt, Widget: WidgetPort, Simple: true},
				{Name: "dmr_jitter", INIKey: "Jitter", Section: "DMR Network", Label: "Jitter Buffer", Type: TypeInt, Widget: WidgetNumber, Unit: "ms"},
				{Name: "dmr_password", INIKey: "Password", Section: "DMR Network", Label: "DMR Password", Type: TypeString, Widget: WidgetSecret, Simple: true, Secret: true},
				{Name: "dmr_debug", INIKey: "Debug", Section: "DMR Network", Label: "Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "DMR Id Lookup", Label: "DMR ID Lookup", Fields: []FieldDescriptor{
				{Name: "dmr_id_file", INIKey: "File", Section: "DMR Id Lookup", Label: "DMR ID File", Type: TypeString, Widget: WidgetPath},
				{Name: "dmr_id_time", INIKey: "Time", Section: "DMR Id Lookup", Label: "DMR ID Reload", Type: TypeInt, Widget: WidgetNumber, Unit: "h"},
			}},
			{Name: "NXDN Id Lookup", Label: "NXDN ID Lookup", Fields: []FieldDescriptor{
				{Name: "nxdn_id_file", INIKey: "File", Section: "NXDN Id Lookup", Label: "NXDN ID File", Type: TypeString, Widget: WidgetPath},
				{Name: "nxdn_id_time", INIKey: "Time", Section: "NXDN Id Lookup", Label: "NXDN ID Reload", Type: TypeInt, Widget: WidgetNumber, Unit: "h"},
			}},
			{Name: "Log", Label: "Log", Fields: []FieldDescriptor{
				{Name: "log_display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Console Log Level", Type: TypeInt, Widget: WidgetNumber},
				{Name: "log_file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber},
				{Name: "log_file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
				{Name: "log_file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Filename Root", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "Enabled", Label: "Enabled", Fields: []FieldDescriptor{
				{Name: "enabled", INIKey: "Enabled", Section: "Enabled", Label: "Enabled", Type: TypeBool, Widget: WidgetToggle, Simple: true},
			}},
		},
	}
}

func init() { Register(NXDN2DMR{}) }
