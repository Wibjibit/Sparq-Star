package schema

type P25Gateway struct {
	Callsign     string `ini:"General.Callsign"     sparq:"simple,label=Callsign,pattern=^[A-Z0-9]{3,10}$,shared=callsign,required=true"`
	RptAddress   string `ini:"General.RptAddress"   sparq:"advanced,label=Repeater Address,widget=host"`
	RptPort      int    `ini:"General.RptPort"      sparq:"advanced,label=Repeater Port,widget=port,min=1,max=65535"`
	LocalAddress string `ini:"General.LocalAddress" sparq:"advanced,label=Local Address,widget=host"`
	LocalPort    int    `ini:"General.LocalPort"    sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`
	Daemon       bool   `ini:"General.Daemon"       sparq:"advanced,label=Daemon,widget=toggle"`
	Debug        bool   `ini:"General.Debug"        sparq:"advanced,label=Debug,widget=toggle"`

	IdLookupName string `ini:"Id Lookup.Name" sparq:"advanced,label=Id Lookup File,widget=path"`
	IdLookupTime int    `ini:"Id Lookup.Time" sparq:"advanced,label=Id Lookup Reload,widget=number,min=0,max=1440,unit=min"`

	VoiceEnabled   bool   `ini:"Voice.Enabled"   sparq:"advanced,label=Voice Enabled,widget=toggle"`
	VoiceLanguage  string `ini:"Voice.Language"  sparq:"advanced,label=Voice Language"`
	VoiceDirectory string `ini:"Voice.Directory" sparq:"advanced,label=Voice Directory,widget=path"`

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
	NetStartup           int    `ini:"Network.Startup"           sparq:"simple,label=Startup Reflector,widget=number,min=0,max=99999"`
	NetInactivityTimeout int    `ini:"Network.InactivityTimeout" sparq:"advanced,label=Inactivity Timeout,widget=number,min=0,max=1440,unit=min"`
	NetRevert            bool   `ini:"Network.Revert"            sparq:"advanced,label=Revert On Timeout,widget=toggle"`
	NetDebug             bool   `ini:"Network.Debug"             sparq:"advanced,label=Net Debug,widget=toggle"`

	RemoteCmdEnable bool `ini:"Remote Commands.Enable" sparq:"advanced,label=Remote Commands Enable,widget=toggle"`
	RemoteCmdPort   int  `ini:"Remote Commands.Port"   sparq:"advanced,label=Remote Commands Port,widget=port,min=1,max=65535"`
}

func (P25Gateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name: "p25gateway", Label: "P25Gateway", INIPath: "/etc/p25gateway", Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z0-9]{3,10}$`, Shared: "callsign", Simple: true, Required: true},
				{Name: "rpt_address", INIKey: "RptAddress", Section: "General", Label: "Repeater Address", Type: TypeString, Widget: WidgetHost},
				{Name: "rpt_port", INIKey: "RptPort", Section: "General", Label: "Repeater Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local_address", INIKey: "LocalAddress", Section: "General", Label: "Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "General", Label: "Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "daemon", INIKey: "Daemon", Section: "General", Label: "Daemon", Type: TypeBool, Widget: WidgetToggle},
				{Name: "debug", INIKey: "Debug", Section: "General", Label: "Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Id Lookup", Label: "Id Lookup", Fields: []FieldDescriptor{
				{Name: "name", INIKey: "Name", Section: "Id Lookup", Label: "Id Lookup File", Type: TypeString, Widget: WidgetPath},
				{Name: "time", INIKey: "Time", Section: "Id Lookup", Label: "Id Lookup Reload", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(1440), Unit: "min"},
			}},
			{Name: "Voice", Label: "Voice", Fields: []FieldDescriptor{
				{Name: "enabled", INIKey: "Enabled", Section: "Voice", Label: "Voice Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "language", INIKey: "Language", Section: "Voice", Label: "Voice Language", Type: TypeString, Widget: WidgetText},
				{Name: "directory", INIKey: "Directory", Section: "Voice", Label: "Voice Directory", Type: TypeString, Widget: WidgetPath},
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
				{Name: "startup", INIKey: "Startup", Section: "Network", Label: "Startup Reflector", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(99999), Simple: true},
				{Name: "inactivity_timeout", INIKey: "InactivityTimeout", Section: "Network", Label: "Inactivity Timeout", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(1440), Unit: "min"},
				{Name: "revert", INIKey: "Revert", Section: "Network", Label: "Revert On Timeout", Type: TypeBool, Widget: WidgetToggle},
				{Name: "debug", INIKey: "Debug", Section: "Network", Label: "Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Remote Commands", Label: "Remote Commands", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "Remote Commands", Label: "Remote Commands Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "port", INIKey: "Port", Section: "Remote Commands", Label: "Remote Commands Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
		},
	}
}

func init() { Register(P25Gateway{}) }
