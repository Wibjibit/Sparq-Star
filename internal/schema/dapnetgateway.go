package schema

type DAPNETGateway struct {
	Callsign     string `ini:"General.Callsign"     sparq:"advanced,label=Callsign,pattern=^[A-Z0-9]{3,10}$,shared=callsign,required=true"`
	RptAddress   string `ini:"General.RptAddress"   sparq:"advanced,label=Repeater Address,widget=host"`
	RptPort      int    `ini:"General.RptPort"      sparq:"advanced,label=Repeater Port,widget=port,min=1,max=65535"`
	LocalAddress string `ini:"General.LocalAddress" sparq:"advanced,label=Local Address,widget=host"`
	LocalPort    int    `ini:"General.LocalPort"    sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Display Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Root"`

	DAPNETAddress string `ini:"DAPNET.Address" sparq:"advanced,label=DAPNET Address,widget=host,pattern=^[A-Za-z0-9.-]+$,required=true"`
	DAPNETPort    int    `ini:"DAPNET.Port"    sparq:"advanced,label=DAPNET Port,widget=port,min=1,max=65535,required=true"`
	DAPNETAuthKey string `ini:"DAPNET.AuthKey" sparq:"simple,label=DAPNET Auth Key,widget=secret,secret=true,shared=aprs_passcode,pattern=^.+$,required=true"`
	DAPNETDebug   bool   `ini:"DAPNET.Debug"   sparq:"advanced,label=DAPNET Debug,widget=toggle"`

	GPSDEnable  bool   `ini:"GPSD.Enable"  sparq:"advanced,label=GPSD Enable,widget=toggle"`
	GPSDAddress string `ini:"GPSD.Address" sparq:"advanced,label=GPSD Address,widget=host"`
	GPSDPort    int    `ini:"GPSD.Port"    sparq:"advanced,label=GPSD Port,widget=port,min=1,max=65535"`
}

func (DAPNETGateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name: "dapnetgateway", Label: "DAPNETGateway", INIPath: "/etc/dapnet", Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z0-9]{3,10}$`, Shared: "callsign", Required: true},
				{Name: "rpt_address", INIKey: "RptAddress", Section: "General", Label: "Repeater Address", Type: TypeString, Widget: WidgetHost},
				{Name: "rpt_port", INIKey: "RptPort", Section: "General", Label: "Repeater Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local_address", INIKey: "LocalAddress", Section: "General", Label: "Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "General", Label: "Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
			{Name: "Log", Label: "Log", Fields: []FieldDescriptor{
				{Name: "display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Display Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
				{Name: "file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Root", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "DAPNET", Label: "DAPNET", Fields: []FieldDescriptor{
				{Name: "address", INIKey: "Address", Section: "DAPNET", Label: "DAPNET Address", Type: TypeString, Widget: WidgetHost, Pattern: `^[A-Za-z0-9.-]+$`, Required: true},
				{Name: "port", INIKey: "Port", Section: "DAPNET", Label: "DAPNET Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535), Required: true},
				{Name: "auth_key", INIKey: "AuthKey", Section: "DAPNET", Label: "DAPNET Auth Key", Type: TypeString, Widget: WidgetSecret, Pattern: `^.+$`, Shared: "aprs_passcode", Simple: true, Required: true, Secret: true},
				{Name: "debug", INIKey: "Debug", Section: "DAPNET", Label: "DAPNET Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "GPSD", Label: "GPSD", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "GPSD", Label: "GPSD Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "GPSD", Label: "GPSD Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "GPSD", Label: "GPSD Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
		},
	}
}

func init() { Register(DAPNETGateway{}) }
