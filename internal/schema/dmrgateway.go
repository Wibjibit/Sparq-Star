package schema

type DMRGateway struct {
	Callsign     string `ini:"General.Callsign"     sparq:"simple,label=Callsign,pattern=^[A-Z0-9]{3,10}$,shared=callsign,required=true"`
	Timeout      int    `ini:"General.Timeout"      sparq:"advanced,label=Timeout,widget=number,min=0,max=3600,unit=s"`
	RptAddress   string `ini:"General.RptAddress"   sparq:"advanced,label=Repeater Address,widget=host"`
	RptPort      int    `ini:"General.RptPort"      sparq:"advanced,label=Repeater Port,widget=port,min=1,max=65535"`
	LocalAddress string `ini:"General.LocalAddress" sparq:"advanced,label=Local Address,widget=host"`
	LocalPort    int    `ini:"General.LocalPort"    sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`
	Debug        bool   `ini:"General.Debug"        sparq:"advanced,label=Debug,widget=toggle"`
	Daemon       bool   `ini:"General.Daemon"       sparq:"advanced,label=Daemon,widget=toggle"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Display Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Root"`

	VoiceEnabled   bool   `ini:"Voice.Enabled"   sparq:"advanced,label=Voice Enabled,widget=toggle"`
	VoiceLanguage  string `ini:"Voice.Language"  sparq:"advanced,label=Voice Language"`
	VoiceDirectory string `ini:"Voice.Directory" sparq:"advanced,label=Voice Directory,widget=path"`

	InfoEnabled     bool    `ini:"Info.Enabled"     sparq:"simple,label=Info Enabled,widget=toggle"`
	InfoRXFrequency int     `ini:"Info.RXFrequency" sparq:"simple,label=RX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz"`
	InfoTXFrequency int     `ini:"Info.TXFrequency" sparq:"simple,label=TX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz"`
	InfoPower       int     `ini:"Info.Power"       sparq:"simple,label=Power,widget=number,min=0,max=100,unit=W"`
	InfoLatitude    float64 `ini:"Info.Latitude"    sparq:"simple,label=Latitude,widget=number,min=-90,max=90"`
	InfoLongitude   float64 `ini:"Info.Longitude"   sparq:"simple,label=Longitude,widget=number,min=-180,max=180"`
	InfoHeight      int     `ini:"Info.Height"      sparq:"advanced,label=Height,widget=number,min=0,max=8849,unit=m"`
	InfoLocation    string  `ini:"Info.Location"    sparq:"simple,label=Location"`
	InfoDescription string  `ini:"Info.Description" sparq:"simple,label=Description"`
	InfoURL         string  `ini:"Info.URL"         sparq:"simple,label=URL,widget=url"`

	XLXEnabled    bool   `ini:"XLX Network.Enabled"    sparq:"simple,label=XLX Enabled,widget=toggle"`
	XLXId         int    `ini:"XLX Network.Id"         sparq:"advanced,label=XLX Id,widget=number,min=0,max=9999999,shared=dmr_id"`
	XLXFile       string `ini:"XLX Network.File"       sparq:"advanced,label=XLX File,widget=path"`
	XLXReloadTime int    `ini:"XLX Network.ReloadTime" sparq:"advanced,label=Reload Time,widget=number,min=0,max=1440,unit=min"`
	XLXSlot       int    `ini:"XLX Network.Slot"       sparq:"advanced,label=Slot,widget=number,min=1,max=2"`
	XLXTG         int    `ini:"XLX Network.TG"         sparq:"advanced,label=Talk Group,widget=number,min=0,max=9999999"`
	XLXBase       int    `ini:"XLX Network.Base"       sparq:"advanced,label=Base,widget=number,min=0,max=9999999"`
	XLXStartup    int    `ini:"XLX Network.Startup"    sparq:"advanced,label=Startup Reflector,widget=number,min=0,max=9999"`
	XLXRelink     int    `ini:"XLX Network.Relink"     sparq:"advanced,label=Relink,widget=number,min=0,max=3600,unit=s"`
	XLXDebug      bool   `ini:"XLX Network.Debug"      sparq:"advanced,label=XLX Debug,widget=toggle"`
	XLXUserCtl    bool   `ini:"XLX Network.UserControl" sparq:"advanced,label=User Control,widget=toggle"`
	XLXModule     string `ini:"XLX Network.Module"     sparq:"advanced,label=XLX Module,pattern=^[A-Z]$"`
	XLXPassword   string `ini:"XLX Network.Password"   sparq:"advanced,label=XLX Password,widget=secret,secret=true"`

	DMRNet1Enabled  bool   `ini:"DMR Network 1.Enabled"  sparq:"simple,label=DMR Net 1 Enabled,widget=toggle"`
	DMRNet1Name     string `ini:"DMR Network 1.Name"     sparq:"advanced,label=DMR Net 1 Name"`
	DMRNet1Address  string `ini:"DMR Network 1.Address"  sparq:"advanced,label=DMR Net 1 Address,widget=host"`
	DMRNet1Port     int    `ini:"DMR Network 1.Port"     sparq:"advanced,label=DMR Net 1 Port,widget=port,min=1,max=65535"`
	DMRNet1Password string `ini:"DMR Network 1.Password" sparq:"advanced,label=DMR Net 1 Password,widget=secret,secret=true"`
	DMRNet1Id       int    `ini:"DMR Network 1.Id"       sparq:"advanced,label=DMR Net 1 Id,widget=number,min=0,max=9999999"`
	DMRNet1Debug    bool   `ini:"DMR Network 1.Debug"    sparq:"advanced,label=DMR Net 1 Debug,widget=toggle"`

	DMRNet2Enabled  bool   `ini:"DMR Network 2.Enabled"  sparq:"simple,label=DMR Net 2 Enabled,widget=toggle"`
	DMRNet2Name     string `ini:"DMR Network 2.Name"     sparq:"advanced,label=DMR Net 2 Name"`
	DMRNet2Address  string `ini:"DMR Network 2.Address"  sparq:"advanced,label=DMR Net 2 Address,widget=host"`
	DMRNet2Port     int    `ini:"DMR Network 2.Port"     sparq:"advanced,label=DMR Net 2 Port,widget=port,min=1,max=65535"`
	DMRNet2Password string `ini:"DMR Network 2.Password" sparq:"advanced,label=DMR Net 2 Password,widget=secret,secret=true"`

	DMRNet3Enabled  bool   `ini:"DMR Network 3.Enabled"  sparq:"simple,label=DMR Net 3 Enabled,widget=toggle"`
	DMRNet3Name     string `ini:"DMR Network 3.Name"     sparq:"advanced,label=DMR Net 3 Name"`
	DMRNet3Address  string `ini:"DMR Network 3.Address"  sparq:"advanced,label=DMR Net 3 Address,widget=host"`
	DMRNet3Port     int    `ini:"DMR Network 3.Port"     sparq:"advanced,label=DMR Net 3 Port,widget=port,min=1,max=65535"`
	DMRNet3Password string `ini:"DMR Network 3.Password" sparq:"advanced,label=DMR Net 3 Password,widget=secret,secret=true"`

	DMRNet4Enabled  bool   `ini:"DMR Network 4.Enabled"  sparq:"simple,label=DMR Net 4 Enabled,widget=toggle"`
	DMRNet4Name     string `ini:"DMR Network 4.Name"     sparq:"advanced,label=DMR Net 4 Name"`
	DMRNet4Address  string `ini:"DMR Network 4.Address"  sparq:"advanced,label=DMR Net 4 Address,widget=host"`
	DMRNet4Port     int    `ini:"DMR Network 4.Port"     sparq:"advanced,label=DMR Net 4 Port,widget=port,min=1,max=65535"`
	DMRNet4Password string `ini:"DMR Network 4.Password" sparq:"advanced,label=DMR Net 4 Password,widget=secret,secret=true"`

	DMRNet5Enabled  bool   `ini:"DMR Network 5.Enabled"  sparq:"simple,label=DMR Net 5 Enabled,widget=toggle"`
	DMRNet5Name     string `ini:"DMR Network 5.Name"     sparq:"advanced,label=DMR Net 5 Name"`
	DMRNet5Address  string `ini:"DMR Network 5.Address"  sparq:"advanced,label=DMR Net 5 Address,widget=host"`
	DMRNet5Port     int    `ini:"DMR Network 5.Port"     sparq:"advanced,label=DMR Net 5 Port,widget=port,min=1,max=65535"`
	DMRNet5Password string `ini:"DMR Network 5.Password" sparq:"advanced,label=DMR Net 5 Password,widget=secret,secret=true"`

	DMRNet6Enabled  bool   `ini:"DMR Network 6.Enabled"  sparq:"simple,label=DMR Net 6 Enabled,widget=toggle"`
	DMRNet6Name     string `ini:"DMR Network 6.Name"     sparq:"advanced,label=DMR Net 6 Name"`
	DMRNet6Address  string `ini:"DMR Network 6.Address"  sparq:"advanced,label=DMR Net 6 Address,widget=host"`
	DMRNet6Port     int    `ini:"DMR Network 6.Port"     sparq:"advanced,label=DMR Net 6 Port,widget=port,min=1,max=65535"`
	DMRNet6Password string `ini:"DMR Network 6.Password" sparq:"advanced,label=DMR Net 6 Password,widget=secret,secret=true"`

	GPSDEnable  bool   `ini:"GPSD.Enable"  sparq:"advanced,label=GPSD Enable,widget=toggle"`
	GPSDAddress string `ini:"GPSD.Address" sparq:"advanced,label=GPSD Address,widget=host"`
	GPSDPort    int    `ini:"GPSD.Port"    sparq:"advanced,label=GPSD Port,widget=port,min=1,max=65535"`

	APRSEnable      bool   `ini:"APRS.Enable"      sparq:"advanced,label=APRS Enable,widget=toggle"`
	APRSAddress     string `ini:"APRS.Address"     sparq:"advanced,label=APRS Address,widget=host"`
	APRSPort        int    `ini:"APRS.Port"        sparq:"advanced,label=APRS Port,widget=port,min=1,max=65535"`
	APRSSuffix      string `ini:"APRS.Suffix"      sparq:"advanced,label=APRS Suffix"`
	APRSDescription string `ini:"APRS.Description" sparq:"advanced,label=APRS Description"`

	DynTGEnabled bool `ini:"Dynamic TG Control.Enabled" sparq:"advanced,label=Dynamic TG Enabled,widget=toggle"`
	DynTGSlot1   int  `ini:"Dynamic TG Control.Slot1"   sparq:"advanced,label=Slot 1 TG,widget=number,min=0,max=9999999"`
	DynTGSlot2   int  `ini:"Dynamic TG Control.Slot2"   sparq:"advanced,label=Slot 2 TG,widget=number,min=0,max=9999999"`

	RemoteCtlEnable  bool   `ini:"Remote Control.Enable"  sparq:"advanced,label=Remote Control Enable,widget=toggle"`
	RemoteCtlAddress string `ini:"Remote Control.Address" sparq:"advanced,label=Remote Control Address,widget=host"`
	RemoteCtlPort    int    `ini:"Remote Control.Port"    sparq:"advanced,label=Remote Control Port,widget=port,min=1,max=65535"`
}

func (DMRGateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "dmrgateway",
		Label:   "DMRGateway",
		INIPath: "/etc/dmrgateway",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z0-9]{3,10}$`, Shared: "callsign", Simple: true, Required: true},
				{Name: "timeout", INIKey: "Timeout", Section: "General", Label: "Timeout", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "rpt_address", INIKey: "RptAddress", Section: "General", Label: "Repeater Address", Type: TypeString, Widget: WidgetHost},
				{Name: "rpt_port", INIKey: "RptPort", Section: "General", Label: "Repeater Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local_address", INIKey: "LocalAddress", Section: "General", Label: "Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "General", Label: "Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "debug", INIKey: "Debug", Section: "General", Label: "Debug", Type: TypeBool, Widget: WidgetToggle},
				{Name: "daemon", INIKey: "Daemon", Section: "General", Label: "Daemon", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Log", Label: "Log", Fields: []FieldDescriptor{
				{Name: "display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Display Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
				{Name: "file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Root", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "Voice", Label: "Voice", Fields: []FieldDescriptor{
				{Name: "enabled", INIKey: "Enabled", Section: "Voice", Label: "Voice Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "language", INIKey: "Language", Section: "Voice", Label: "Voice Language", Type: TypeString, Widget: WidgetText},
				{Name: "directory", INIKey: "Directory", Section: "Voice", Label: "Voice Directory", Type: TypeString, Widget: WidgetPath},
			}},
			{Name: "Info", Label: "Info", Fields: []FieldDescriptor{
				{Name: "enabled", INIKey: "Enabled", Section: "Info", Label: "Info Enabled", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Min: mmdvmFloat(1000000), Max: mmdvmFloat(1300000000), Unit: "Hz", Simple: true},
				{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Min: mmdvmFloat(1000000), Max: mmdvmFloat(1300000000), Unit: "Hz", Simple: true},
				{Name: "power", INIKey: "Power", Section: "Info", Label: "Power", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100), Unit: "W", Simple: true},
				{Name: "latitude", INIKey: "Latitude", Section: "Info", Label: "Latitude", Type: TypeFloat, Widget: WidgetNumber, Min: mmdvmFloat(-90), Max: mmdvmFloat(90), Simple: true},
				{Name: "longitude", INIKey: "Longitude", Section: "Info", Label: "Longitude", Type: TypeFloat, Widget: WidgetNumber, Min: mmdvmFloat(-180), Max: mmdvmFloat(180), Simple: true},
				{Name: "height", INIKey: "Height", Section: "Info", Label: "Height", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(8849), Unit: "m"},
				{Name: "location", INIKey: "Location", Section: "Info", Label: "Location", Type: TypeString, Widget: WidgetText, Simple: true},
				{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText, Simple: true},
				{Name: "url", INIKey: "URL", Section: "Info", Label: "URL", Type: TypeString, Widget: WidgetURL, Simple: true},
			}},
			{Name: "XLX Network", Label: "XLX Network", Fields: []FieldDescriptor{
				{Name: "enabled", INIKey: "Enabled", Section: "XLX Network", Label: "XLX Enabled", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "id", INIKey: "Id", Section: "XLX Network", Label: "XLX Id", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(9999999), Shared: "dmr_id"},
				{Name: "file", INIKey: "File", Section: "XLX Network", Label: "XLX File", Type: TypeString, Widget: WidgetPath},
				{Name: "reload_time", INIKey: "ReloadTime", Section: "XLX Network", Label: "Reload Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(1440), Unit: "min"},
				{Name: "slot", INIKey: "Slot", Section: "XLX Network", Label: "Slot", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(1), Max: mmdvmFloat(2)},
				{Name: "tg", INIKey: "TG", Section: "XLX Network", Label: "Talk Group", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(9999999)},
				{Name: "base", INIKey: "Base", Section: "XLX Network", Label: "Base", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(9999999)},
				{Name: "startup", INIKey: "Startup", Section: "XLX Network", Label: "Startup Reflector", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(9999)},
				{Name: "relink", INIKey: "Relink", Section: "XLX Network", Label: "Relink", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "XLX Network", Label: "XLX Debug", Type: TypeBool, Widget: WidgetToggle},
				{Name: "user_control", INIKey: "UserControl", Section: "XLX Network", Label: "User Control", Type: TypeBool, Widget: WidgetToggle},
				{Name: "module", INIKey: "Module", Section: "XLX Network", Label: "XLX Module", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z]$`},
				{Name: "password", INIKey: "Password", Section: "XLX Network", Label: "XLX Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
			}},
			dmrNet(1), dmrNet(2), dmrNet(3), dmrNet(4), dmrNet(5), dmrNet(6),
			{Name: "GPSD", Label: "GPSD", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "GPSD", Label: "GPSD Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "GPSD", Label: "GPSD Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "GPSD", Label: "GPSD Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
			{Name: "APRS", Label: "APRS", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "APRS", Label: "APRS Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "APRS", Label: "APRS Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "APRS", Label: "APRS Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "suffix", INIKey: "Suffix", Section: "APRS", Label: "APRS Suffix", Type: TypeString, Widget: WidgetText},
				{Name: "description", INIKey: "Description", Section: "APRS", Label: "APRS Description", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "Dynamic TG Control", Label: "Dynamic TG Control", Fields: []FieldDescriptor{
				{Name: "enabled", INIKey: "Enabled", Section: "Dynamic TG Control", Label: "Dynamic TG Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "slot1", INIKey: "Slot1", Section: "Dynamic TG Control", Label: "Slot 1 TG", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(9999999)},
				{Name: "slot2", INIKey: "Slot2", Section: "Dynamic TG Control", Label: "Slot 2 TG", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(9999999)},
			}},
			{Name: "Remote Control", Label: "Remote Control", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "Remote Control", Label: "Remote Control Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "Remote Control", Label: "Remote Control Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "Remote Control", Label: "Remote Control Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
		},
	}
}

func dmrNet(n int) SectionDescriptor {
	sec := "DMR Network " + string(rune('0'+n))
	return SectionDescriptor{Name: sec, Label: sec, Fields: []FieldDescriptor{
		{Name: "enabled", INIKey: "Enabled", Section: sec, Label: sec + " Enabled", Type: TypeBool, Widget: WidgetToggle, Simple: true},
		{Name: "name", INIKey: "Name", Section: sec, Label: sec + " Name", Type: TypeString, Widget: WidgetText},
		{Name: "address", INIKey: "Address", Section: sec, Label: sec + " Address", Type: TypeString, Widget: WidgetHost},
		{Name: "port", INIKey: "Port", Section: sec, Label: sec + " Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
		{Name: "password", INIKey: "Password", Section: sec, Label: sec + " Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
	}}
}

func init() { Register(DMRGateway{}) }
