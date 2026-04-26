package schema

type YSFGateway struct {
	Callsign     string `ini:"General.Callsign"     sparq:"simple,label=Callsign,pattern=^[A-Z0-9]{3,10}$,shared=callsign,required=true"`
	Suffix       string `ini:"General.Suffix"       sparq:"advanced,label=Suffix,pattern=^[A-Z0-9]{1,4}$"`
	Id           int    `ini:"General.Id"           sparq:"simple,label=DMR ID,widget=number,min=1,max=9999999,shared=dmr_id,required=true"`
	RptAddress   string `ini:"General.RptAddress"   sparq:"advanced,label=Repeater Address,widget=host"`
	RptPort      int    `ini:"General.RptPort"      sparq:"advanced,label=Repeater Port,widget=port,min=1,max=65535"`
	LocalAddress string `ini:"General.LocalAddress" sparq:"advanced,label=Local Address,widget=host"`
	LocalPort    int    `ini:"General.LocalPort"    sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`
	Debug        bool   `ini:"General.Debug"        sparq:"advanced,label=Debug,widget=toggle"`
	Daemon       bool   `ini:"General.Daemon"       sparq:"advanced,label=Daemon,widget=toggle"`

	InfoRXFrequency int     `ini:"Info.RXFrequency" sparq:"simple,label=RX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz"`
	InfoTXFrequency int     `ini:"Info.TXFrequency" sparq:"simple,label=TX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz"`
	InfoPower       int     `ini:"Info.Power"       sparq:"simple,label=Power,widget=number,min=0,max=100,unit=W"`
	InfoLatitude    float64 `ini:"Info.Latitude"    sparq:"simple,label=Latitude,widget=number,min=-90,max=90"`
	InfoLongitude   float64 `ini:"Info.Longitude"   sparq:"simple,label=Longitude,widget=number,min=-180,max=180"`
	InfoHeight      int     `ini:"Info.Height"      sparq:"advanced,label=Height,widget=number,min=0,max=8849,unit=m"`
	InfoName        string  `ini:"Info.Name"        sparq:"simple,label=Name"`
	InfoDescription string  `ini:"Info.Description" sparq:"simple,label=Description"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Display Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Root"`

	APRSEnable      bool   `ini:"APRS.Enable"      sparq:"advanced,label=APRS Enable,widget=toggle"`
	APRSAddress     string `ini:"APRS.Address"     sparq:"advanced,label=APRS Address,widget=host"`
	APRSPort        int    `ini:"APRS.Port"        sparq:"advanced,label=APRS Port,widget=port,min=1,max=65535"`
	APRSSuffix      string `ini:"APRS.Suffix"      sparq:"advanced,label=APRS Suffix"`
	APRSDescription string `ini:"APRS.Description" sparq:"advanced,label=APRS Description"`

	NetworkStartup    string `ini:"Network.Startup"           sparq:"simple,label=Startup Room,pattern=^[A-Z0-9]{2,10}$"`
	NetworkInactivity int    `ini:"Network.InactivityTimeout" sparq:"advanced,label=Inactivity Timeout,widget=number,min=0,max=1440,unit=min"`
	NetworkRevert     bool   `ini:"Network.Revert"            sparq:"advanced,label=Revert On Timeout,widget=toggle"`
	NetworkDebug      bool   `ini:"Network.Debug"             sparq:"advanced,label=Network Debug,widget=toggle"`

	YSFEnable bool   `ini:"YSF Network.Enable" sparq:"simple,label=YSF Network Enable,widget=toggle"`
	YSFPort   int    `ini:"YSF Network.Port"   sparq:"advanced,label=YSF Port,widget=port,min=1,max=65535"`
	YSFHosts  string `ini:"YSF Network.Hosts"  sparq:"advanced,label=YSF Hosts File,widget=path"`

	FCSEnable bool   `ini:"FCS Network.Enable" sparq:"simple,label=FCS Network Enable,widget=toggle"`
	FCSRooms  string `ini:"FCS Network.Rooms"  sparq:"advanced,label=FCS Rooms File,widget=path"`

	GPSDEnable  bool   `ini:"GPSD.Enable"  sparq:"advanced,label=GPSD Enable,widget=toggle"`
	GPSDAddress string `ini:"GPSD.Address" sparq:"advanced,label=GPSD Address,widget=host"`
	GPSDPort    int    `ini:"GPSD.Port"    sparq:"advanced,label=GPSD Port,widget=port,min=1,max=65535"`
}

func (YSFGateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name: "ysfgateway", Label: "YSFGateway", INIPath: "/etc/ysfgateway", Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z0-9]{3,10}$`, Shared: "callsign", Simple: true, Required: true},
				{Name: "suffix", INIKey: "Suffix", Section: "General", Label: "Suffix", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z0-9]{1,4}$`},
				{Name: "id", INIKey: "Id", Section: "General", Label: "DMR ID", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(1), Max: mmdvmFloat(9999999), Shared: "dmr_id", Simple: true, Required: true},
				{Name: "rpt_address", INIKey: "RptAddress", Section: "General", Label: "Repeater Address", Type: TypeString, Widget: WidgetHost},
				{Name: "rpt_port", INIKey: "RptPort", Section: "General", Label: "Repeater Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local_address", INIKey: "LocalAddress", Section: "General", Label: "Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "General", Label: "Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "debug", INIKey: "Debug", Section: "General", Label: "Debug", Type: TypeBool, Widget: WidgetToggle},
				{Name: "daemon", INIKey: "Daemon", Section: "General", Label: "Daemon", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Info", Label: "Info", Fields: []FieldDescriptor{
				{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Min: mmdvmFloat(1000000), Max: mmdvmFloat(1300000000), Unit: "Hz", Simple: true},
				{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Min: mmdvmFloat(1000000), Max: mmdvmFloat(1300000000), Unit: "Hz", Simple: true},
				{Name: "power", INIKey: "Power", Section: "Info", Label: "Power", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100), Unit: "W", Simple: true},
				{Name: "latitude", INIKey: "Latitude", Section: "Info", Label: "Latitude", Type: TypeFloat, Widget: WidgetNumber, Min: mmdvmFloat(-90), Max: mmdvmFloat(90), Simple: true},
				{Name: "longitude", INIKey: "Longitude", Section: "Info", Label: "Longitude", Type: TypeFloat, Widget: WidgetNumber, Min: mmdvmFloat(-180), Max: mmdvmFloat(180), Simple: true},
				{Name: "height", INIKey: "Height", Section: "Info", Label: "Height", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(8849), Unit: "m"},
				{Name: "name", INIKey: "Name", Section: "Info", Label: "Name", Type: TypeString, Widget: WidgetText, Simple: true},
				{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText, Simple: true},
			}},
			{Name: "Log", Label: "Log", Fields: []FieldDescriptor{
				{Name: "display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Display Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
				{Name: "file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Root", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "APRS", Label: "APRS", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "APRS", Label: "APRS Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "APRS", Label: "APRS Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "APRS", Label: "APRS Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "suffix", INIKey: "Suffix", Section: "APRS", Label: "APRS Suffix", Type: TypeString, Widget: WidgetText},
				{Name: "description", INIKey: "Description", Section: "APRS", Label: "APRS Description", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "Network", Label: "Network", Fields: []FieldDescriptor{
				{Name: "startup", INIKey: "Startup", Section: "Network", Label: "Startup Room", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z0-9]{2,10}$`, Simple: true},
				{Name: "inactivity_timeout", INIKey: "InactivityTimeout", Section: "Network", Label: "Inactivity Timeout", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(1440), Unit: "min"},
				{Name: "revert", INIKey: "Revert", Section: "Network", Label: "Revert On Timeout", Type: TypeBool, Widget: WidgetToggle},
				{Name: "debug", INIKey: "Debug", Section: "Network", Label: "Network Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "YSF Network", Label: "YSF Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "YSF Network", Label: "YSF Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "port", INIKey: "Port", Section: "YSF Network", Label: "YSF Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "hosts", INIKey: "Hosts", Section: "YSF Network", Label: "YSF Hosts File", Type: TypeString, Widget: WidgetPath},
			}},
			{Name: "FCS Network", Label: "FCS Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "FCS Network", Label: "FCS Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "rooms", INIKey: "Rooms", Section: "FCS Network", Label: "FCS Rooms File", Type: TypeString, Widget: WidgetPath},
			}},
			{Name: "GPSD", Label: "GPSD", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "GPSD", Label: "GPSD Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "GPSD", Label: "GPSD Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "GPSD", Label: "GPSD Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
		},
	}
}

func init() { Register(YSFGateway{}) }
