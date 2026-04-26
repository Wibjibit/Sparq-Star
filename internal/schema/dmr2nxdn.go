package schema

type DMR2NXDN struct {
	NXDNCallsign     string `ini:"NXDN Network.Callsign"     sparq:"advanced,label=NXDN Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$"`
	NXDNId           int    `ini:"NXDN Network.Id"           sparq:"advanced,label=NXDN ID"`
	NXDNRAN          int    `ini:"NXDN Network.RAN"          sparq:"advanced,label=RAN,widget=number,min=0,max=63"`
	NXDNDstAddress   string `ini:"NXDN Network.DstAddress"   sparq:"advanced,label=NXDN Destination Address,widget=host"`
	NXDNDstPort      int    `ini:"NXDN Network.DstPort"      sparq:"advanced,label=NXDN Destination Port,widget=port,min=1,max=65535"`
	NXDNLocalAddress string `ini:"NXDN Network.LocalAddress" sparq:"advanced,label=NXDN Local Address,widget=host"`
	NXDNLocalPort    int    `ini:"NXDN Network.LocalPort"    sparq:"advanced,label=NXDN Local Port,widget=port,min=1,max=65535"`
	NXDNDaemon       int    `ini:"NXDN Network.Daemon"       sparq:"advanced,label=Run as Daemon,widget=toggle,min=0,max=1"`

	DMRId        int    `ini:"DMR Network.Id"        sparq:"advanced,label=DMR ID,shared=dmr_id,required=true"`
	DMRAddress   string `ini:"DMR Network.Address"   sparq:"advanced,label=DMR Server Address,widget=host"`
	DMRPort      int    `ini:"DMR Network.Port"      sparq:"advanced,label=DMR Server Port,widget=port,min=1,max=65535"`
	DMRPassword  string `ini:"DMR Network.Password"  sparq:"advanced,label=DMR Password,widget=secret,secret=true"`
	DMRSlot      int    `ini:"DMR Network.Slot"      sparq:"advanced,label=DMR Slot,widget=number,min=1,max=2"`
	DMRColorCode int    `ini:"DMR Network.ColorCode" sparq:"advanced,label=Colour Code,widget=number,min=0,max=15"`

	DMRIdLookupFile  string `ini:"DMR Id Lookup.File"  sparq:"advanced,label=DMR ID Lookup File,widget=path"`
	DMRIdLookupTime  int    `ini:"DMR Id Lookup.Time"  sparq:"advanced,label=DMR Lookup Refresh,widget=number,unit=h"`
	NXDNIdLookupFile string `ini:"NXDN Id Lookup.File" sparq:"advanced,label=NXDN ID Lookup File,widget=path"`
	NXDNIdLookupTime int    `ini:"NXDN Id Lookup.Time" sparq:"advanced,label=NXDN Lookup Refresh,widget=number,unit=h"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Console Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Filename Root"`

	Enabled int `ini:"Enabled.Enabled" sparq:"simple,label=Enabled,widget=toggle,min=0,max=1"`
}

func (DMR2NXDN) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "dmr2nxdn",
		Label:   "DMR2NXDN",
		INIPath: "/etc/dmr2nxdn",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{
				Name: "NXDN Network", Label: "NXDN Network",
				Fields: []FieldDescriptor{
					{Name: "nxdn_callsign", INIKey: "Callsign", Section: "NXDN Network", Label: "NXDN Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign"},
					{Name: "nxdn_id", INIKey: "Id", Section: "NXDN Network", Label: "NXDN ID", Type: TypeInt, Widget: WidgetNumber},
					{Name: "nxdn_ran", INIKey: "RAN", Section: "NXDN Network", Label: "RAN", Type: TypeInt, Widget: WidgetNumber},
					{Name: "nxdn_dst_address", INIKey: "DstAddress", Section: "NXDN Network", Label: "NXDN Destination Address", Type: TypeString, Widget: WidgetHost},
					{Name: "nxdn_dst_port", INIKey: "DstPort", Section: "NXDN Network", Label: "NXDN Destination Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "nxdn_local_address", INIKey: "LocalAddress", Section: "NXDN Network", Label: "NXDN Local Address", Type: TypeString, Widget: WidgetHost},
					{Name: "nxdn_local_port", INIKey: "LocalPort", Section: "NXDN Network", Label: "NXDN Local Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "nxdn_daemon", INIKey: "Daemon", Section: "NXDN Network", Label: "Run as Daemon", Type: TypeBool, Widget: WidgetToggle},
				},
			},
			{
				Name: "DMR Network", Label: "DMR Network",
				Fields: []FieldDescriptor{
					{Name: "dmr_id", INIKey: "Id", Section: "DMR Network", Label: "DMR ID", Type: TypeInt, Widget: WidgetNumber, Shared: "dmr_id", Required: true},
					{Name: "dmr_address", INIKey: "Address", Section: "DMR Network", Label: "DMR Server Address", Type: TypeString, Widget: WidgetHost},
					{Name: "dmr_port", INIKey: "Port", Section: "DMR Network", Label: "DMR Server Port", Type: TypeInt, Widget: WidgetPort},
					{Name: "dmr_password", INIKey: "Password", Section: "DMR Network", Label: "DMR Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
					{Name: "dmr_slot", INIKey: "Slot", Section: "DMR Network", Label: "DMR Slot", Type: TypeInt, Widget: WidgetNumber},
					{Name: "dmr_color_code", INIKey: "ColorCode", Section: "DMR Network", Label: "Colour Code", Type: TypeInt, Widget: WidgetNumber},
				},
			},
			{
				Name: "DMR Id Lookup", Label: "DMR Id Lookup",
				Fields: []FieldDescriptor{
					{Name: "dmr_id_lookup_file", INIKey: "File", Section: "DMR Id Lookup", Label: "DMR ID Lookup File", Type: TypeString, Widget: WidgetPath},
					{Name: "dmr_id_lookup_time", INIKey: "Time", Section: "DMR Id Lookup", Label: "DMR Lookup Refresh", Type: TypeInt, Widget: WidgetNumber, Unit: "h"},
				},
			},
			{
				Name: "NXDN Id Lookup", Label: "NXDN Id Lookup",
				Fields: []FieldDescriptor{
					{Name: "nxdn_id_lookup_file", INIKey: "File", Section: "NXDN Id Lookup", Label: "NXDN ID Lookup File", Type: TypeString, Widget: WidgetPath},
					{Name: "nxdn_id_lookup_time", INIKey: "Time", Section: "NXDN Id Lookup", Label: "NXDN Lookup Refresh", Type: TypeInt, Widget: WidgetNumber, Unit: "h"},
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

func init() { Register(DMR2NXDN{}) }
