package schema

type NXDNGateway struct {
	Callsign    string `ini:"General.Callsign"    sparq:"simple,label=Callsign,pattern=^[A-Z0-9]{3,10}$,shared=callsign,required=true"`
	Suffix      string `ini:"General.Suffix"      sparq:"advanced,label=Suffix"`
	RptProtocol string `ini:"General.RptProtocol" sparq:"advanced,label=Repeater Protocol,widget=select,enum=Icom|Kenwood|MMDVM"`
	RptAddress  string `ini:"General.RptAddress"  sparq:"advanced,label=Repeater Address,widget=host"`
	RptPort     int    `ini:"General.RptPort"     sparq:"advanced,label=Repeater Port,widget=port,min=1,max=65535"`
	MyPort      int    `ini:"General.LocalPort"   sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`
	Daemon      bool   `ini:"General.Daemon"      sparq:"advanced,label=Daemon,widget=toggle"`

	InfoRXFrequency int     `ini:"Info.RXFrequency" sparq:"simple,label=RX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz"`
	InfoTXFrequency int     `ini:"Info.TXFrequency" sparq:"simple,label=TX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz"`
	InfoPower       int     `ini:"Info.Power"       sparq:"simple,label=Power,widget=number,min=0,max=100,unit=W"`
	InfoLatitude    float64 `ini:"Info.Latitude"    sparq:"simple,label=Latitude,widget=number,min=-90,max=90"`
	InfoLongitude   float64 `ini:"Info.Longitude"   sparq:"simple,label=Longitude,widget=number,min=-180,max=180"`
	InfoHeight      int     `ini:"Info.Height"      sparq:"advanced,label=Height,widget=number,min=0,max=8849,unit=m"`
	InfoName        string  `ini:"Info.Name"        sparq:"simple,label=Name"`
	InfoDescription string  `ini:"Info.Description" sparq:"simple,label=Description"`

	VoiceEnabled   bool   `ini:"Voice.Enabled"   sparq:"advanced,label=Voice Enabled,widget=toggle"`
	VoiceLanguage  string `ini:"Voice.Language"  sparq:"advanced,label=Voice Language"`
	VoiceDirectory string `ini:"Voice.Directory" sparq:"advanced,label=Voice Directory,widget=path"`

	APRSEnable      bool   `ini:"APRS.Enable"      sparq:"simple,label=APRS Enable,widget=toggle"`
	APRSAddress     string `ini:"APRS.Address"     sparq:"advanced,label=APRS Address,widget=host"`
	APRSPort        int    `ini:"APRS.Port"        sparq:"advanced,label=APRS Port,widget=port,min=1,max=65535"`
	APRSSuffix      string `ini:"APRS.Suffix"      sparq:"advanced,label=APRS Suffix"`
	APRSDescription string `ini:"APRS.Description" sparq:"advanced,label=APRS Description"`

	IdLookupName string `ini:"Id Lookup.Name" sparq:"advanced,label=Id Lookup File,widget=path"`
	IdLookupTime int    `ini:"Id Lookup.Time" sparq:"advanced,label=Id Lookup Reload,widget=number,min=0,max=1440,unit=min"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Display Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Root"`

	NetPort              int    `ini:"Network.Port"              sparq:"advanced,label=Net Port,widget=port,min=1,max=65535"`
	NetHostsFile1        string `ini:"Network.HostsFile1"        sparq:"advanced,label=Hosts File 1,widget=path"`
	NetHostsFile2        string `ini:"Network.HostsFile2"        sparq:"advanced,label=Hosts File 2,widget=path"`
	NetReloadTime        int    `ini:"Network.ReloadTime"        sparq:"advanced,label=Reload Time,widget=number,min=0,max=1440,unit=min"`
	NetParrotAddress     string `ini:"Network.ParrotAddress"     sparq:"advanced,label=Parrot Address,widget=host"`
	NetParrotPort        int    `ini:"Network.ParrotPort"        sparq:"advanced,label=Parrot Port,widget=port,min=1,max=65535"`
	NetNXCoreAddress     string `ini:"Network.NXCoreAddress"     sparq:"advanced,label=NXCore Address,widget=host"`
	NetNXCorePort        int    `ini:"Network.NXCorePort"        sparq:"advanced,label=NXCore Port,widget=port,min=1,max=65535"`
	NetStartup           int    `ini:"Network.Startup"           sparq:"simple,label=Startup Reflector,widget=number,min=0,max=99999"`
	NetInactivityTimeout int    `ini:"Network.InactivityTimeout" sparq:"advanced,label=Inactivity Timeout,widget=number,min=0,max=1440,unit=min"`
	NetRevert            bool   `ini:"Network.Revert"            sparq:"advanced,label=Revert On Timeout,widget=toggle"`
	NetDebug             bool   `ini:"Network.Debug"             sparq:"advanced,label=Net Debug,widget=toggle"`

	GPSDEnable  bool   `ini:"GPSD.Enable"  sparq:"advanced,label=GPSD Enable,widget=toggle"`
	GPSDAddress string `ini:"GPSD.Address" sparq:"advanced,label=GPSD Address,widget=host"`
	GPSDPort    int    `ini:"GPSD.Port"    sparq:"advanced,label=GPSD Port,widget=port,min=1,max=65535"`

	RemoteCmdEnable bool `ini:"Remote Commands.Enable" sparq:"advanced,label=Remote Commands Enable,widget=toggle"`
	RemoteCmdPort   int  `ini:"Remote Commands.Port"   sparq:"advanced,label=Remote Commands Port,widget=port,min=1,max=65535"`
}

func (NXDNGateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name: "nxdngateway", Label: "NXDNGateway", INIPath: "/etc/nxdngateway", Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z0-9]{3,10}$`, Shared: "callsign", Simple: true, Required: true},
				{Name: "suffix", INIKey: "Suffix", Section: "General", Label: "Suffix", Type: TypeString, Widget: WidgetText},
				{Name: "rpt_protocol", INIKey: "RptProtocol", Section: "General", Label: "Repeater Protocol", Type: TypeEnum, Widget: WidgetSelect, Enum: []string{"Icom", "Kenwood", "MMDVM"}},
				{Name: "rpt_address", INIKey: "RptAddress", Section: "General", Label: "Repeater Address", Type: TypeString, Widget: WidgetHost},
				{Name: "rpt_port", INIKey: "RptPort", Section: "General", Label: "Repeater Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local_port", INIKey: "LocalPort", Section: "General", Label: "Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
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
			{Name: "Voice", Label: "Voice", Fields: []FieldDescriptor{
				{Name: "enabled", INIKey: "Enabled", Section: "Voice", Label: "Voice Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "language", INIKey: "Language", Section: "Voice", Label: "Voice Language", Type: TypeString, Widget: WidgetText},
				{Name: "directory", INIKey: "Directory", Section: "Voice", Label: "Voice Directory", Type: TypeString, Widget: WidgetPath},
			}},
			{Name: "APRS", Label: "APRS", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "APRS", Label: "APRS Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "address", INIKey: "Address", Section: "APRS", Label: "APRS Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "APRS", Label: "APRS Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "suffix", INIKey: "Suffix", Section: "APRS", Label: "APRS Suffix", Type: TypeString, Widget: WidgetText},
				{Name: "description", INIKey: "Description", Section: "APRS", Label: "APRS Description", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "Id Lookup", Label: "Id Lookup", Fields: []FieldDescriptor{
				{Name: "name", INIKey: "Name", Section: "Id Lookup", Label: "Id Lookup File", Type: TypeString, Widget: WidgetPath},
				{Name: "time", INIKey: "Time", Section: "Id Lookup", Label: "Id Lookup Reload", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(1440), Unit: "min"},
			}},
			{Name: "Log", Label: "Log", Fields: []FieldDescriptor{
				{Name: "display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Display Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
				{Name: "file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Root", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "Network", Label: "Network", Fields: []FieldDescriptor{
				{Name: "port", INIKey: "Port", Section: "Network", Label: "Net Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "hosts_file1", INIKey: "HostsFile1", Section: "Network", Label: "Hosts File 1", Type: TypeString, Widget: WidgetPath},
				{Name: "hosts_file2", INIKey: "HostsFile2", Section: "Network", Label: "Hosts File 2", Type: TypeString, Widget: WidgetPath},
				{Name: "reload_time", INIKey: "ReloadTime", Section: "Network", Label: "Reload Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(1440), Unit: "min"},
				{Name: "parrot_address", INIKey: "ParrotAddress", Section: "Network", Label: "Parrot Address", Type: TypeString, Widget: WidgetHost},
				{Name: "parrot_port", INIKey: "ParrotPort", Section: "Network", Label: "Parrot Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "nx_core_address", INIKey: "NXCoreAddress", Section: "Network", Label: "NXCore Address", Type: TypeString, Widget: WidgetHost},
				{Name: "nx_core_port", INIKey: "NXCorePort", Section: "Network", Label: "NXCore Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "startup", INIKey: "Startup", Section: "Network", Label: "Startup Reflector", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(99999), Simple: true},
				{Name: "inactivity_timeout", INIKey: "InactivityTimeout", Section: "Network", Label: "Inactivity Timeout", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(1440), Unit: "min"},
				{Name: "revert", INIKey: "Revert", Section: "Network", Label: "Revert On Timeout", Type: TypeBool, Widget: WidgetToggle},
				{Name: "debug", INIKey: "Debug", Section: "Network", Label: "Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "GPSD", Label: "GPSD", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "GPSD", Label: "GPSD Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "GPSD", Label: "GPSD Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "GPSD", Label: "GPSD Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
			{Name: "Remote Commands", Label: "Remote Commands", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "Remote Commands", Label: "Remote Commands Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "port", INIKey: "Port", Section: "Remote Commands", Label: "Remote Commands Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
		},
	}
}

func init() { Register(NXDNGateway{}) }
