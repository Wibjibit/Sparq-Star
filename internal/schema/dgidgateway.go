package schema

// DGIdGateway models the static sections of /etc/dgidgateway. The per-DGID
// sections ([DGId=N]) are dynamic and keyed on a variable suffix; they are NOT
// modelled as Go struct fields here and are handled separately by the helper's
// config-write path. A follow-up phase adds a typed repeating-section model.
type DGIdGateway struct {
	Callsign     string `ini:"General.Callsign"     sparq:"simple,label=Callsign,pattern=^[A-Z0-9]{3,10}$,shared=callsign,required=true"`
	Suffix       string `ini:"General.Suffix"       sparq:"advanced,label=Suffix"`
	Id           int    `ini:"General.Id"           sparq:"simple,label=DMR ID,widget=number,min=1,max=9999999,shared=dmr_id,required=true"`
	RptAddress   string `ini:"General.RptAddress"   sparq:"advanced,label=Repeater Address,widget=host"`
	RptPort      int    `ini:"General.RptPort"      sparq:"advanced,label=Repeater Port,widget=port,min=1,max=65535"`
	LocalAddress string `ini:"General.LocalAddress" sparq:"advanced,label=Local Address,widget=host"`
	LocalPort    int    `ini:"General.LocalPort"    sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`
	RFHangTime   int    `ini:"General.RFHangTime"   sparq:"advanced,label=RF Hang Time,widget=number,min=0,max=3600,unit=s"`
	NetHangTime  int    `ini:"General.NetHangTime"  sparq:"advanced,label=Net Hang Time,widget=number,min=0,max=3600,unit=s"`
	Bleep        bool   `ini:"General.Bleep"        sparq:"advanced,label=Bleep,widget=toggle"`
	Daemon       bool   `ini:"General.Daemon"       sparq:"advanced,label=Daemon,widget=toggle"`
	Debug        bool   `ini:"General.Debug"        sparq:"advanced,label=Debug,widget=toggle"`

	InfoRXFrequency int     `ini:"Info.RXFrequency" sparq:"simple,label=RX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz"`
	InfoTXFrequency int     `ini:"Info.TXFrequency" sparq:"simple,label=TX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz"`
	InfoPower       int     `ini:"Info.Power"       sparq:"simple,label=Power,widget=number,min=0,max=100,unit=W"`
	InfoLatitude    float64 `ini:"Info.Latitude"    sparq:"simple,label=Latitude,widget=number,min=-90,max=90"`
	InfoLongitude   float64 `ini:"Info.Longitude"   sparq:"simple,label=Longitude,widget=number,min=-180,max=180"`
	InfoHeight      int     `ini:"Info.Height"      sparq:"advanced,label=Height,widget=number,min=0,max=8849,unit=m"`
	InfoDescription string  `ini:"Info.Description" sparq:"simple,label=Description"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Display Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Root"`
	LogFileRotate   bool   `ini:"Log.FileRotate"   sparq:"advanced,label=Rotate Log,widget=toggle"`

	APRSEnable      bool   `ini:"APRS.Enable"      sparq:"advanced,label=APRS Enable,widget=toggle"`
	APRSAddress     string `ini:"APRS.Address"     sparq:"advanced,label=APRS Address,widget=host"`
	APRSPort        int    `ini:"APRS.Port"        sparq:"advanced,label=APRS Port,widget=port,min=1,max=65535"`
	APRSSuffix      string `ini:"APRS.Suffix"      sparq:"advanced,label=APRS Suffix"`
	APRSDescription string `ini:"APRS.Description" sparq:"advanced,label=APRS Description"`

	YSFHosts          string `ini:"YSF Network.Hosts"       sparq:"advanced,label=YSF Hosts File,widget=path"`
	YSFRFHangTime     int    `ini:"YSF Network.RFHangTime"  sparq:"advanced,label=YSF RF Hang Time,widget=number,min=0,max=3600,unit=s"`
	YSFNetHangTime    int    `ini:"YSF Network.NetHangTime" sparq:"advanced,label=YSF Net Hang Time,widget=number,min=0,max=3600,unit=s"`
	YSFDebug          bool   `ini:"YSF Network.Debug"       sparq:"advanced,label=YSF Net Debug,widget=toggle"`

	FCSRFHangTime  int  `ini:"FCS Network.RFHangTime"  sparq:"advanced,label=FCS RF Hang Time,widget=number,min=0,max=3600,unit=s"`
	FCSNetHangTime int  `ini:"FCS Network.NetHangTime" sparq:"advanced,label=FCS Net Hang Time,widget=number,min=0,max=3600,unit=s"`
	FCSDebug       bool `ini:"FCS Network.Debug"       sparq:"advanced,label=FCS Net Debug,widget=toggle"`

	IMRSRFHangTime  int  `ini:"IMRS Network.RFHangTime"  sparq:"advanced,label=IMRS RF Hang Time,widget=number,min=0,max=3600,unit=s"`
	IMRSNetHangTime int  `ini:"IMRS Network.NetHangTime" sparq:"advanced,label=IMRS Net Hang Time,widget=number,min=0,max=3600,unit=s"`
	IMRSDebug       bool `ini:"IMRS Network.Debug"       sparq:"advanced,label=IMRS Net Debug,widget=toggle"`

	GPSDEnable  bool   `ini:"GPSD.Enable"  sparq:"advanced,label=GPSD Enable,widget=toggle"`
	GPSDAddress string `ini:"GPSD.Address" sparq:"advanced,label=GPSD Address,widget=host"`
	GPSDPort    int    `ini:"GPSD.Port"    sparq:"advanced,label=GPSD Port,widget=port,min=1,max=65535"`

	Enabled bool `ini:"Enabled.Enabled" sparq:"simple,label=Gateway Enabled,widget=toggle"`
}

func (DGIdGateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name: "dgidgateway", Label: "DGIdGateway", INIPath: "/etc/dgidgateway", Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z0-9]{3,10}$`, Shared: "callsign", Simple: true, Required: true},
				{Name: "suffix", INIKey: "Suffix", Section: "General", Label: "Suffix", Type: TypeString, Widget: WidgetText},
				{Name: "id", INIKey: "Id", Section: "General", Label: "DMR ID", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(1), Max: mmdvmFloat(9999999), Shared: "dmr_id", Simple: true, Required: true},
				{Name: "rpt_address", INIKey: "RptAddress", Section: "General", Label: "Repeater Address", Type: TypeString, Widget: WidgetHost},
				{Name: "rpt_port", INIKey: "RptPort", Section: "General", Label: "Repeater Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local_address", INIKey: "LocalAddress", Section: "General", Label: "Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "General", Label: "Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "rf_hang_time", INIKey: "RFHangTime", Section: "General", Label: "RF Hang Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "net_hang_time", INIKey: "NetHangTime", Section: "General", Label: "Net Hang Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "bleep", INIKey: "Bleep", Section: "General", Label: "Bleep", Type: TypeBool, Widget: WidgetToggle},
				{Name: "daemon", INIKey: "Daemon", Section: "General", Label: "Daemon", Type: TypeBool, Widget: WidgetToggle},
				{Name: "debug", INIKey: "Debug", Section: "General", Label: "Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Info", Label: "Info", Fields: []FieldDescriptor{
				{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Min: mmdvmFloat(1000000), Max: mmdvmFloat(1300000000), Unit: "Hz", Simple: true},
				{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Min: mmdvmFloat(1000000), Max: mmdvmFloat(1300000000), Unit: "Hz", Simple: true},
				{Name: "power", INIKey: "Power", Section: "Info", Label: "Power", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100), Unit: "W", Simple: true},
				{Name: "latitude", INIKey: "Latitude", Section: "Info", Label: "Latitude", Type: TypeFloat, Widget: WidgetNumber, Min: mmdvmFloat(-90), Max: mmdvmFloat(90), Simple: true},
				{Name: "longitude", INIKey: "Longitude", Section: "Info", Label: "Longitude", Type: TypeFloat, Widget: WidgetNumber, Min: mmdvmFloat(-180), Max: mmdvmFloat(180), Simple: true},
				{Name: "height", INIKey: "Height", Section: "Info", Label: "Height", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(8849), Unit: "m"},
				{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText, Simple: true},
			}},
			{Name: "Log", Label: "Log", Fields: []FieldDescriptor{
				{Name: "display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Display Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
				{Name: "file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Root", Type: TypeString, Widget: WidgetText},
				{Name: "file_rotate", INIKey: "FileRotate", Section: "Log", Label: "Rotate Log", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "APRS", Label: "APRS", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "APRS", Label: "APRS Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "APRS", Label: "APRS Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "APRS", Label: "APRS Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "suffix", INIKey: "Suffix", Section: "APRS", Label: "APRS Suffix", Type: TypeString, Widget: WidgetText},
				{Name: "description", INIKey: "Description", Section: "APRS", Label: "APRS Description", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "YSF Network", Label: "YSF Network", Fields: []FieldDescriptor{
				{Name: "hosts", INIKey: "Hosts", Section: "YSF Network", Label: "YSF Hosts File", Type: TypeString, Widget: WidgetPath},
				{Name: "rf_hang_time", INIKey: "RFHangTime", Section: "YSF Network", Label: "YSF RF Hang Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "net_hang_time", INIKey: "NetHangTime", Section: "YSF Network", Label: "YSF Net Hang Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "YSF Network", Label: "YSF Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "FCS Network", Label: "FCS Network", Fields: []FieldDescriptor{
				{Name: "rf_hang_time", INIKey: "RFHangTime", Section: "FCS Network", Label: "FCS RF Hang Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "net_hang_time", INIKey: "NetHangTime", Section: "FCS Network", Label: "FCS Net Hang Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "FCS Network", Label: "FCS Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "IMRS Network", Label: "IMRS Network", Fields: []FieldDescriptor{
				{Name: "rf_hang_time", INIKey: "RFHangTime", Section: "IMRS Network", Label: "IMRS RF Hang Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "net_hang_time", INIKey: "NetHangTime", Section: "IMRS Network", Label: "IMRS Net Hang Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "IMRS Network", Label: "IMRS Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "GPSD", Label: "GPSD", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "GPSD", Label: "GPSD Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "Address", Section: "GPSD", Label: "GPSD Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "GPSD", Label: "GPSD Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
			{Name: "Enabled", Label: "Enabled", Fields: []FieldDescriptor{
				{Name: "enabled", INIKey: "Enabled", Section: "Enabled", Label: "Gateway Enabled", Type: TypeBool, Widget: WidgetToggle, Simple: true},
			}},
		},
	}
}

func init() { Register(DGIdGateway{}) }
