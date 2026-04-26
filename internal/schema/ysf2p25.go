package schema

type YSF2P25 struct {
	RXFrequency int    `ini:"Info.RXFrequency" sparq:"advanced,label=RX Frequency,widget=frequency,unit=Hz"`
	TXFrequency int    `ini:"Info.TXFrequency" sparq:"advanced,label=TX Frequency,widget=frequency,unit=Hz"`
	Description string `ini:"Info.Description" sparq:"advanced,label=Description"`

	YSFCallsign      string `ini:"YSF Network.Callsign"      sparq:"advanced,label=YSF Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$"`
	YSFSuffix        string `ini:"YSF Network.Suffix"        sparq:"advanced,label=YSF Suffix,pattern=^[A-Z0-9]{1,2}$"`
	YSFDstAddress    string `ini:"YSF Network.DstAddress"    sparq:"advanced,label=YSF Destination Address,widget=host"`
	YSFDstPort       int    `ini:"YSF Network.DstPort"       sparq:"advanced,label=YSF Destination Port,widget=port,min=1,max=65535"`
	YSFLocalAddress  string `ini:"YSF Network.LocalAddress"  sparq:"advanced,label=YSF Local Address,widget=host"`
	YSFLocalPort     int    `ini:"YSF Network.LocalPort"     sparq:"advanced,label=YSF Local Port,widget=port,min=1,max=65535"`
	YSFEnableWiresX  int    `ini:"YSF Network.EnableWiresX"  sparq:"advanced,label=Enable Wires-X,widget=toggle,min=0,max=1"`
	YSFRemoteGateway int    `ini:"YSF Network.RemoteGateway" sparq:"advanced,label=Remote Gateway,widget=toggle,min=0,max=1"`
	YSFDaemon        int    `ini:"YSF Network.Daemon"        sparq:"advanced,label=Run as Daemon,widget=toggle,min=0,max=1"`

	P25Id      int    `ini:"P25 Network.Id"      sparq:"advanced,label=P25 ID,shared=dmr_id,required=true"`
	P25NAC     int    `ini:"P25 Network.NAC"     sparq:"advanced,label=NAC,widget=number,min=0,max=4095"`
	P25Address string `ini:"P25 Network.Address" sparq:"advanced,label=P25 Address,widget=host"`
	P25Port    int    `ini:"P25 Network.Port"    sparq:"advanced,label=P25 Port,widget=port,min=1,max=65535"`
	P25DstId   int    `ini:"P25 Network.DstId"   sparq:"advanced,label=Destination TG,widget=number"`

	DMRIdLookupFile string `ini:"DMR Id Lookup.File" sparq:"advanced,label=DMR ID Lookup File,widget=path"`
	DMRIdLookupTime int    `ini:"DMR Id Lookup.Time" sparq:"advanced,label=Lookup Refresh,widget=number,unit=h"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Console Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Filename Root"`

	Enabled int `ini:"Enabled.Enabled" sparq:"simple,label=Enabled,widget=toggle,min=0,max=1"`
}

func (YSF2P25) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "ysf2p25",
		Label:   "YSF2P25",
		INIPath: "/etc/ysf2p25",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{
				Name: "Info", Label: "Info",
				Fields: []FieldDescriptor{
					{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
					{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
					{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText},
				},
			},
			{
				Name: "YSF Network", Label: "YSF Network",
				Fields: []FieldDescriptor{
					{Name: "ysf_callsign", INIKey: "Callsign", Section: "YSF Network", Label: "YSF Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign"},
					{Name: "ysf_suffix", INIKey: "Suffix", Section: "YSF Network", Label: "YSF Suffix", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9]{1,2}$"},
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
				Name: "P25 Network", Label: "P25 Network",
				Fields: []FieldDescriptor{
					{Name: "p25_id", INIKey: "Id", Section: "P25 Network", Label: "P25 ID", Type: TypeInt, Widget: WidgetNumber, Shared: "dmr_id", Required: true},
					{Name: "p25_nac", INIKey: "NAC", Section: "P25 Network", Label: "NAC", Type: TypeInt, Widget: WidgetNumber},
					{Name: "p25_address", INIKey: "Address", Section: "P25 Network", Label: "P25 Address", Type: TypeString, Widget: WidgetHost},
					{Name: "p25_port", INIKey: "Port", Section: "P25 Network", Label: "P25 Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "p25_dst_id", INIKey: "DstId", Section: "P25 Network", Label: "Destination TG", Type: TypeInt, Widget: WidgetNumber},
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
				Name: "Enabled", Label: "Enabled",
				Fields: []FieldDescriptor{
					{Name: "enabled", INIKey: "Enabled", Section: "Enabled", Label: "Enabled", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				},
			},
		},
	}
}

func init() { Register(YSF2P25{}) }
