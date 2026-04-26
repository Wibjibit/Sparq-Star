package schema

type YSF2NXDN struct {
	RXFrequency int     `ini:"Info.RXFrequency" sparq:"advanced,label=RX Frequency,widget=frequency,unit=Hz"`
	TXFrequency int     `ini:"Info.TXFrequency" sparq:"advanced,label=TX Frequency,widget=frequency,unit=Hz"`
	Latitude    float64 `ini:"Info.Latitude"    sparq:"advanced,label=Latitude,widget=number,min=-90,max=90"`
	Longitude   float64 `ini:"Info.Longitude"   sparq:"advanced,label=Longitude,widget=number,min=-180,max=180"`
	Height      int     `ini:"Info.Height"      sparq:"advanced,label=Antenna Height,widget=number,unit=m"`
	Description string  `ini:"Info.Description" sparq:"advanced,label=Description"`

	YSFCallsign      string `ini:"YSF Network.Callsign"      sparq:"advanced,label=YSF Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$"`
	YSFSuffix        string `ini:"YSF Network.Suffix"        sparq:"advanced,label=YSF Suffix,pattern=^[A-Z0-9]{1,2}$"`
	YSFId            int    `ini:"YSF Network.Id"            sparq:"advanced,label=YSF Radio ID"`
	YSFDstAddress    string `ini:"YSF Network.DstAddress"    sparq:"advanced,label=YSF Destination Address,widget=host"`
	YSFDstPort       int    `ini:"YSF Network.DstPort"       sparq:"advanced,label=YSF Destination Port,widget=port,min=1,max=65535"`
	YSFLocalAddress  string `ini:"YSF Network.LocalAddress"  sparq:"advanced,label=YSF Local Address,widget=host"`
	YSFLocalPort     int    `ini:"YSF Network.LocalPort"     sparq:"advanced,label=YSF Local Port,widget=port,min=1,max=65535"`
	YSFEnableWiresX  int    `ini:"YSF Network.EnableWiresX"  sparq:"advanced,label=Enable Wires-X,widget=toggle,min=0,max=1"`
	YSFRemoteGateway int    `ini:"YSF Network.RemoteGateway" sparq:"advanced,label=Remote Gateway,widget=toggle,min=0,max=1"`
	YSFDaemon        int    `ini:"YSF Network.Daemon"        sparq:"advanced,label=Run as Daemon,widget=toggle,min=0,max=1"`

	NXDNId              int    `ini:"NXDN Network.Id"              sparq:"advanced,label=NXDN ID,shared=dmr_id,required=true"`
	NXDNRAN             int    `ini:"NXDN Network.RAN"             sparq:"advanced,label=RAN,widget=number,min=0,max=63"`
	NXDNProtocolVersion int    `ini:"NXDN Network.ProtocolVersion" sparq:"advanced,label=Protocol Version,widget=number,min=1,max=2"`
	NXDNAddress         string `ini:"NXDN Network.Address"         sparq:"advanced,label=NXDN Address,widget=host"`
	NXDNPort            int    `ini:"NXDN Network.Port"            sparq:"advanced,label=NXDN Port,widget=port,min=1,max=65535"`

	NXDNIdLookupFile string `ini:"NXDN Id Lookup.File" sparq:"advanced,label=NXDN ID Lookup File,widget=path"`
	NXDNIdLookupTime int    `ini:"NXDN Id Lookup.Time" sparq:"advanced,label=Lookup Refresh,widget=number,unit=h"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Console Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Filename Root"`

	APRSEnable  int    `ini:"aprs.fi.Enable"  sparq:"advanced,label=APRS-FI Enable,widget=toggle,min=0,max=1"`
	APRSRefresh int    `ini:"aprs.fi.Refresh" sparq:"advanced,label=APRS-FI Refresh,widget=number,unit=s"`
	APRSAPIKey  string `ini:"aprs.fi.APIKey"  sparq:"advanced,label=APRS-FI API Key,widget=secret,secret=true"`

	Enabled int `ini:"Enabled.Enabled" sparq:"simple,label=Enabled,widget=toggle,min=0,max=1"`
}

func (YSF2NXDN) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "ysf2nxdn",
		Label:   "YSF2NXDN",
		INIPath: "/etc/ysf2nxdn",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{
				Name: "Info", Label: "Info",
				Fields: []FieldDescriptor{
					{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
					{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
					{Name: "latitude", INIKey: "Latitude", Section: "Info", Label: "Latitude", Type: TypeFloat, Widget: WidgetNumber},
					{Name: "longitude", INIKey: "Longitude", Section: "Info", Label: "Longitude", Type: TypeFloat, Widget: WidgetNumber},
					{Name: "height", INIKey: "Height", Section: "Info", Label: "Antenna Height", Type: TypeInt, Widget: WidgetNumber, Unit: "m"},
					{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText},
				},
			},
			{
				Name: "YSF Network", Label: "YSF Network",
				Fields: []FieldDescriptor{
					{Name: "ysf_callsign", INIKey: "Callsign", Section: "YSF Network", Label: "YSF Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign"},
					{Name: "ysf_suffix", INIKey: "Suffix", Section: "YSF Network", Label: "YSF Suffix", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9]{1,2}$"},
					{Name: "ysf_id", INIKey: "Id", Section: "YSF Network", Label: "YSF Radio ID", Type: TypeInt, Widget: WidgetNumber},
					{Name: "ysf_dst_address", INIKey: "DstAddress", Section: "YSF Network", Label: "YSF Destination Address", Type: TypeString, Widget: WidgetHost},
					{Name: "ysf_dst_port", INIKey: "DstPort", Section: "YSF Network", Label: "YSF Destination Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "ysf_local_address", INIKey: "LocalAddress", Section: "YSF Network", Label: "YSF Local Address", Type: TypeString, Widget: WidgetHost},
					{Name: "ysf_local_port", INIKey: "LocalPort", Section: "YSF Network", Label: "YSF Local Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "ysf_enable_wires_x", INIKey: "EnableWiresX", Section: "YSF Network", Label: "Enable Wires-X", Type: TypeBool, Widget: WidgetToggle},
					{Name: "ysf_remote_gateway", INIKey: "RemoteGateway", Section: "YSF Network", Label: "Remote Gateway", Type: TypeBool, Widget: WidgetToggle},
					{Name: "ysf_daemon", INIKey: "Daemon", Section: "YSF Network", Label: "Run as Daemon", Type: TypeBool, Widget: WidgetToggle},
				},
			},
			{
				Name: "NXDN Network", Label: "NXDN Network",
				Fields: []FieldDescriptor{
					{Name: "nxdn_id", INIKey: "Id", Section: "NXDN Network", Label: "NXDN ID", Type: TypeInt, Widget: WidgetNumber, Shared: "dmr_id", Required: true},
					{Name: "nxdn_ran", INIKey: "RAN", Section: "NXDN Network", Label: "RAN", Type: TypeInt, Widget: WidgetNumber},
					{Name: "nxdn_protocol_version", INIKey: "ProtocolVersion", Section: "NXDN Network", Label: "Protocol Version", Type: TypeInt, Widget: WidgetNumber},
					{Name: "nxdn_address", INIKey: "Address", Section: "NXDN Network", Label: "NXDN Address", Type: TypeString, Widget: WidgetHost},
					{Name: "nxdn_port", INIKey: "Port", Section: "NXDN Network", Label: "NXDN Port", Type: TypeInt, Widget: WidgetPort},
				},
			},
			{
				Name: "NXDN Id Lookup", Label: "NXDN Id Lookup",
				Fields: []FieldDescriptor{
					{Name: "nxdn_id_lookup_file", INIKey: "File", Section: "NXDN Id Lookup", Label: "NXDN ID Lookup File", Type: TypeString, Widget: WidgetPath},
					{Name: "nxdn_id_lookup_time", INIKey: "Time", Section: "NXDN Id Lookup", Label: "Lookup Refresh", Type: TypeInt, Widget: WidgetNumber, Unit: "h"},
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
				Name: "aprs.fi", Label: "APRS-FI",
				Fields: []FieldDescriptor{
					{Name: "aprs_enable", INIKey: "Enable", Section: "aprs.fi", Label: "APRS-FI Enable", Type: TypeBool, Widget: WidgetToggle},
					{Name: "aprs_refresh", INIKey: "Refresh", Section: "aprs.fi", Label: "APRS-FI Refresh", Type: TypeInt, Widget: WidgetNumber, Unit: "s"},
					{Name: "aprs_api_key", INIKey: "APIKey", Section: "aprs.fi", Label: "APRS-FI API Key", Type: TypeString, Widget: WidgetSecret, Secret: true},
				},
			},
			{
				Name: "Enabled", Label: "Enabled",
				Fields: []FieldDescriptor{
					{Name: "enabled", INIKey: "Enabled", Section: "Enabled", Label: "Enabled", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				},
			},
		},
	}
}

func init() { Register(YSF2NXDN{}) }
