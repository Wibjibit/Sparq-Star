package schema

type DMR2YSF struct {
	YSFCallsign     string `ini:"YSF Network.Callsign"     sparq:"advanced,label=YSF Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$"`
	YSFId           int    `ini:"YSF Network.Id"           sparq:"advanced,label=YSF Radio ID"`
	YSFRptAddress   string `ini:"YSF Network.RptAddress"   sparq:"advanced,label=YSF Repeater Address,widget=host"`
	YSFRptPort      int    `ini:"YSF Network.RptPort"      sparq:"advanced,label=YSF Repeater Port,widget=port,min=1,max=65535"`
	YSFLocalAddress string `ini:"YSF Network.LocalAddress" sparq:"advanced,label=YSF Local Address,widget=host"`
	YSFLocalPort    int    `ini:"YSF Network.LocalPort"    sparq:"advanced,label=YSF Local Port,widget=port,min=1,max=65535"`
	YSFFCSRooms     string `ini:"YSF Network.FCSRooms"     sparq:"advanced,label=FCS Rooms File,widget=path"`
	YSFDaemon       int    `ini:"YSF Network.Daemon"       sparq:"advanced,label=Run as Daemon,widget=toggle,min=0,max=1"`

	DMRId        int    `ini:"DMR Network.Id"        sparq:"advanced,label=DMR ID,shared=dmr_id,required=true"`
	DMRAddress   string `ini:"DMR Network.Address"   sparq:"advanced,label=DMR Server Address,widget=host"`
	DMRPort      int    `ini:"DMR Network.Port"      sparq:"advanced,label=DMR Server Port,widget=port,min=1,max=65535"`
	DMRPassword  string `ini:"DMR Network.Password"  sparq:"advanced,label=DMR Password,widget=secret,secret=true"`
	DMRColorCode int    `ini:"DMR Network.ColorCode" sparq:"advanced,label=Colour Code,widget=number,min=0,max=15"`
	DMRSlot      int    `ini:"DMR Network.Slot"      sparq:"advanced,label=DMR Slot,widget=number,min=1,max=2"`

	DMRIdLookupFile string `ini:"DMR Id Lookup.File" sparq:"advanced,label=DMR ID Lookup File,widget=path"`
	DMRIdLookupTime int    `ini:"DMR Id Lookup.Time" sparq:"advanced,label=Lookup Refresh,widget=number,unit=h"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Console Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Filename Root"`

	Enabled int `ini:"Enabled.Enabled" sparq:"simple,label=Enabled,widget=toggle,min=0,max=1"`
}

func (DMR2YSF) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "dmr2ysf",
		Label:   "DMR2YSF",
		INIPath: "/etc/dmr2ysf",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{
				Name: "YSF Network", Label: "YSF Network",
				Fields: []FieldDescriptor{
					{Name: "ysf_callsign", INIKey: "Callsign", Section: "YSF Network", Label: "YSF Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign"},
					{Name: "ysf_id", INIKey: "Id", Section: "YSF Network", Label: "YSF Radio ID", Type: TypeInt, Widget: WidgetNumber},
					{Name: "ysf_rpt_address", INIKey: "RptAddress", Section: "YSF Network", Label: "YSF Repeater Address", Type: TypeString, Widget: WidgetHost},
					{Name: "ysf_rpt_port", INIKey: "RptPort", Section: "YSF Network", Label: "YSF Repeater Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "ysf_local_address", INIKey: "LocalAddress", Section: "YSF Network", Label: "YSF Local Address", Type: TypeString, Widget: WidgetHost},
					{Name: "ysf_local_port", INIKey: "LocalPort", Section: "YSF Network", Label: "YSF Local Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "ysf_fcs_rooms", INIKey: "FCSRooms", Section: "YSF Network", Label: "FCS Rooms File", Type: TypeString, Widget: WidgetPath},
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
					{Name: "dmr_color_code", INIKey: "ColorCode", Section: "DMR Network", Label: "Colour Code", Type: TypeInt, Widget: WidgetNumber},
					{Name: "dmr_slot", INIKey: "Slot", Section: "DMR Network", Label: "DMR Slot", Type: TypeInt, Widget: WidgetNumber},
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

func init() { Register(DMR2YSF{}) }
