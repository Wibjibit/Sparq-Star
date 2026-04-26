package schema

type YSF2DMR struct {
	RXFrequency int     `ini:"Info.RXFrequency" sparq:"advanced,label=RX Frequency,widget=frequency,unit=Hz"`
	TXFrequency int     `ini:"Info.TXFrequency" sparq:"advanced,label=TX Frequency,widget=frequency,unit=Hz"`
	Power       int     `ini:"Info.Power"       sparq:"advanced,label=Power,widget=number,min=0,max=100,unit=W"`
	Latitude    float64 `ini:"Info.Latitude"    sparq:"advanced,label=Latitude,widget=number,min=-90,max=90"`
	Longitude   float64 `ini:"Info.Longitude"   sparq:"advanced,label=Longitude,widget=number,min=-180,max=180"`
	Height      int     `ini:"Info.Height"      sparq:"advanced,label=Antenna Height,widget=number,unit=m"`
	Location    string  `ini:"Info.Location"    sparq:"advanced,label=Location"`
	Description string  `ini:"Info.Description" sparq:"advanced,label=Description"`
	URL         string  `ini:"Info.URL"         sparq:"advanced,label=URL,widget=url"`

	YSFCallsign      string `ini:"YSF Network.Callsign"      sparq:"advanced,label=YSF Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$"`
	YSFSuffix        string `ini:"YSF Network.Suffix"        sparq:"advanced,label=YSF Suffix,pattern=^[A-Z0-9]{1,2}$"`
	YSFId            int    `ini:"YSF Network.Id"            sparq:"advanced,label=YSF Radio ID"`
	YSFDstAddress    string `ini:"YSF Network.DstAddress"    sparq:"advanced,label=YSF Destination Address,widget=host"`
	YSFDstPort       int    `ini:"YSF Network.DstPort"       sparq:"advanced,label=YSF Destination Port,widget=port,min=1,max=65535"`
	YSFLocalAddress  string `ini:"YSF Network.LocalAddress"  sparq:"advanced,label=YSF Local Address,widget=host"`
	YSFLocalPort     int    `ini:"YSF Network.LocalPort"     sparq:"advanced,label=YSF Local Port,widget=port,min=1,max=65535"`
	YSFEnableWiresX  int    `ini:"YSF Network.EnableWiresX"  sparq:"advanced,label=Enable Wires-X,widget=toggle,min=0,max=1"`
	YSFRemoteGateway int    `ini:"YSF Network.RemoteGateway" sparq:"advanced,label=Remote Gateway,widget=toggle,min=0,max=1"`
	YSFJitterBuffer  int    `ini:"YSF Network.JitterBuffer"  sparq:"advanced,label=YSF Jitter Buffer,widget=number,unit=ms"`
	YSFDaemon        int    `ini:"YSF Network.Daemon"        sparq:"advanced,label=Run as Daemon,widget=toggle,min=0,max=1"`

	DMRId        int    `ini:"DMR Network.Id"        sparq:"advanced,label=DMR ID,shared=dmr_id,required=true"`
	DMRAddress   string `ini:"DMR Network.Address"   sparq:"advanced,label=DMR Server Address,widget=host"`
	DMRPort      int    `ini:"DMR Network.Port"      sparq:"advanced,label=DMR Server Port,widget=port,min=1,max=65535"`
	DMRPassword  string `ini:"DMR Network.Password"  sparq:"advanced,label=DMR Password,widget=secret,secret=true"`
	DMRLocal     int    `ini:"DMR Network.Local"     sparq:"advanced,label=DMR Local Port,widget=port,min=1,max=65535"`
	DMRJitter    int    `ini:"DMR Network.Jitter"    sparq:"advanced,label=DMR Jitter,widget=number,unit=ms"`
	DMRSlot      int    `ini:"DMR Network.Slot"      sparq:"advanced,label=DMR Slot,widget=number,min=1,max=2"`
	DMRColorCode int    `ini:"DMR Network.ColorCode" sparq:"advanced,label=Colour Code,widget=number,min=0,max=15"`
	DMRGroupCall int    `ini:"DMR Network.GroupCall" sparq:"advanced,label=Group Call,widget=toggle,min=0,max=1"`
	DMRDstId     int    `ini:"DMR Network.DstId"     sparq:"advanced,label=Destination TG"`
	DMRDebug     int    `ini:"DMR Network.Debug"     sparq:"advanced,label=DMR Debug,widget=toggle,min=0,max=1"`

	DMRIdLookupFile string `ini:"DMR Id Lookup.File" sparq:"advanced,label=DMR ID Lookup File,widget=path"`
	DMRIdLookupTime int    `ini:"DMR Id Lookup.Time" sparq:"advanced,label=Lookup Refresh,widget=number,unit=h"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Console Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Filename Root"`

	APRSEnable  int    `ini:"aprs.fi.Enable"   sparq:"advanced,label=APRS-FI Enable,widget=toggle,min=0,max=1"`
	APRSRefresh int    `ini:"aprs.fi.Refresh"  sparq:"advanced,label=APRS-FI Refresh,widget=number,unit=s"`
	APRSAPIKey  string `ini:"aprs.fi.APIKey"   sparq:"advanced,label=APRS-FI API Key,widget=secret,secret=true,shared=aprs_passcode"`

	Enabled int `ini:"Enabled.Enabled" sparq:"simple,label=Enabled,widget=toggle,min=0,max=1"`
}

func (YSF2DMR) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "ysf2dmr",
		Label:   "YSF2DMR",
		INIPath: "/etc/ysf2dmr",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{
				Name: "Info", Label: "Info",
				Fields: []FieldDescriptor{
					{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
					{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
					{Name: "power", INIKey: "Power", Section: "Info", Label: "Power", Type: TypeInt, Widget: WidgetNumber, Unit: "W"},
					{Name: "latitude", INIKey: "Latitude", Section: "Info", Label: "Latitude", Type: TypeFloat, Widget: WidgetNumber},
					{Name: "longitude", INIKey: "Longitude", Section: "Info", Label: "Longitude", Type: TypeFloat, Widget: WidgetNumber},
					{Name: "height", INIKey: "Height", Section: "Info", Label: "Antenna Height", Type: TypeInt, Widget: WidgetNumber, Unit: "m"},
					{Name: "location", INIKey: "Location", Section: "Info", Label: "Location", Type: TypeString, Widget: WidgetText},
					{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText},
					{Name: "url", INIKey: "URL", Section: "Info", Label: "URL", Type: TypeString, Widget: WidgetURL},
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
					{Name: "ysf_jitter_buffer", INIKey: "JitterBuffer", Section: "YSF Network", Label: "YSF Jitter Buffer", Type: TypeInt, Widget: WidgetNumber, Unit: "ms"},
					{Name: "ysf_daemon", INIKey: "Daemon", Section: "YSF Network", Label: "Run as Daemon", Type: TypeBool, Widget: WidgetToggle},
				},
			},
			{
				Name: "DMR Network", Label: "DMR Network",
				Fields: []FieldDescriptor{
					{Name: "dmr_id", INIKey: "Id", Section: "DMR Network", Label: "DMR ID", Type: TypeInt, Widget: WidgetNumber, Shared: "dmr_id", Required: true},
					{Name: "dmr_address", INIKey: "Address", Section: "DMR Network", Label: "DMR Server Address", Type: TypeString, Widget: WidgetHost},
					{Name: "dmr_port", INIKey: "Port", Section: "DMR Network", Label: "DMR Server Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "dmr_password", INIKey: "Password", Section: "DMR Network", Label: "DMR Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
					{Name: "dmr_local", INIKey: "Local", Section: "DMR Network", Label: "DMR Local Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "dmr_jitter", INIKey: "Jitter", Section: "DMR Network", Label: "DMR Jitter", Type: TypeInt, Widget: WidgetNumber, Unit: "ms"},
					{Name: "dmr_slot", INIKey: "Slot", Section: "DMR Network", Label: "DMR Slot", Type: TypeInt, Widget: WidgetNumber},
					{Name: "dmr_color_code", INIKey: "ColorCode", Section: "DMR Network", Label: "Colour Code", Type: TypeInt, Widget: WidgetNumber},
					{Name: "dmr_group_call", INIKey: "GroupCall", Section: "DMR Network", Label: "Group Call", Type: TypeBool, Widget: WidgetToggle},
					{Name: "dmr_dst_id", INIKey: "DstId", Section: "DMR Network", Label: "Destination TG", Type: TypeInt, Widget: WidgetNumber},
					{Name: "dmr_debug", INIKey: "Debug", Section: "DMR Network", Label: "DMR Debug", Type: TypeBool, Widget: WidgetToggle},
				},
			},
			{
				Name: "DMR Id Lookup", Label: "DMR Id Lookup",
				Fields: []FieldDescriptor{
					{Name: "dmr_id_lookup_file", INIKey: "File", Section: "DMR Id Lookup", Label: "DMR ID Lookup File", Type: TypeString, Widget: WidgetPath},
					{Name: "dmr_id_lookup_time", INIKey: "Time", Section: "DMR Id Lookup", Label: "Lookup Refresh", Type: TypeInt, Widget: WidgetNumber, Unit: "h"},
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
					{Name: "aprs_api_key", INIKey: "APIKey", Section: "aprs.fi", Label: "APRS-FI API Key", Type: TypeString, Widget: WidgetSecret, Shared: "aprs_passcode", Secret: true},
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

func init() { Register(YSF2DMR{}) }
