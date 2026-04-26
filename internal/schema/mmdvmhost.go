package schema

type MMDVMHost struct {
	Callsign    string `ini:"General.Callsign"    sparq:"simple,label=Callsign,help=Your amateur radio callsign,pattern=^[A-Z0-9]{3,10}$,shared=callsign,required=true"`
	ID          int    `ini:"General.Id"          sparq:"simple,label=DMR ID,help=Your DMR/CCS7 ID,widget=number,min=1,max=9999999,shared=dmr_id,required=true"`
	Timeout     int    `ini:"General.Timeout"     sparq:"advanced,label=Timeout,widget=number,min=0,max=3600,unit=s"`
	Duplex      bool   `ini:"General.Duplex"      sparq:"simple,label=Duplex,help=Simplex or duplex hotspot,widget=toggle"`
	ModeHang    int    `ini:"General.ModeHang"    sparq:"advanced,label=Mode Hang,widget=number,min=0,max=3600,unit=s"`
	RFModeHang  int    `ini:"General.RFModeHang"  sparq:"advanced,label=RF Mode Hang,widget=number,min=0,max=3600,unit=s"`
	NetModeHang int    `ini:"General.NetModeHang" sparq:"advanced,label=Net Mode Hang,widget=number,min=0,max=3600,unit=s"`
	Display     string `ini:"General.Display"     sparq:"simple,label=Display,help=Attached display driver,widget=select,enum=None|TFT Serial|Nextion|HD44780|OLED|LCDproc|CAST"`
	Daemon      bool   `ini:"General.Daemon"      sparq:"advanced,label=Run as Daemon,widget=toggle"`

	RXFrequency int     `ini:"Info.RXFrequency" sparq:"simple,label=RX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz,required=true"`
	TXFrequency int     `ini:"Info.TXFrequency" sparq:"simple,label=TX Frequency,widget=frequency,min=1000000,max=1300000000,unit=Hz,required=true"`
	Power       int     `ini:"Info.Power"       sparq:"simple,label=Power,widget=number,min=0,max=100,unit=W"`
	Latitude    float64 `ini:"Info.Latitude"    sparq:"simple,label=Latitude,widget=number,min=-90,max=90"`
	Longitude   float64 `ini:"Info.Longitude"   sparq:"simple,label=Longitude,widget=number,min=-180,max=180"`
	Height      int     `ini:"Info.Height"      sparq:"advanced,label=Height,widget=number,min=0,max=8849,unit=m"`
	Location    string  `ini:"Info.Location"    sparq:"simple,label=Location,help=Town and grid square"`
	Description string  `ini:"Info.Description" sparq:"simple,label=Description"`
	URL         string  `ini:"Info.URL"         sparq:"simple,label=URL,widget=url"`

	LogDisplayLevel int    `ini:"Log.DisplayLevel" sparq:"advanced,label=Display Log Level,widget=number,min=0,max=6"`
	LogFileLevel    int    `ini:"Log.FileLevel"    sparq:"advanced,label=File Log Level,widget=number,min=0,max=6"`
	LogFilePath     string `ini:"Log.FilePath"     sparq:"advanced,label=Log Path,widget=path,shared=log_path"`
	LogFileRoot     string `ini:"Log.FileRoot"     sparq:"advanced,label=Log Root"`
	LogFileRotate   bool   `ini:"Log.FileRotate"   sparq:"advanced,label=Rotate Log,widget=toggle"`

	CWIdEnable bool `ini:"CW Id.Enable" sparq:"advanced,label=CW Id Enable,widget=toggle"`
	CWIdTime   int  `ini:"CW Id.Time"   sparq:"advanced,label=CW Id Time,widget=number,min=0,max=240,unit=min"`

	ModemPort             string `ini:"Modem.Port"             sparq:"advanced,label=Modem Port,widget=path,shared=modem_port,pattern=^(/dev/|modem|null).+$,required=true"`
	ModemProtocol         string `ini:"Modem.Protocol"         sparq:"advanced,label=Modem Protocol,widget=select,enum=uart|i2c|udp"`
	ModemRXOffset         int    `ini:"Modem.RXOffset"         sparq:"advanced,label=RX Offset,widget=number,min=-10000,max=10000,unit=Hz"`
	ModemTXOffset         int    `ini:"Modem.TXOffset"         sparq:"advanced,label=TX Offset,widget=number,min=-10000,max=10000,unit=Hz"`
	ModemRXDCOffset       int    `ini:"Modem.RXDCOffset"       sparq:"advanced,label=RX DC Offset,widget=number,min=-128,max=127"`
	ModemTXDCOffset       int    `ini:"Modem.TXDCOffset"       sparq:"advanced,label=TX DC Offset,widget=number,min=-128,max=127"`
	ModemRFLevel          int    `ini:"Modem.RFLevel"          sparq:"advanced,label=RF Level,widget=number,min=0,max=100,unit=%"`
	ModemRXLevel          int    `ini:"Modem.RXLevel"          sparq:"advanced,label=RX Level,widget=number,min=0,max=100,unit=%"`
	ModemTXLevel          int    `ini:"Modem.TXLevel"          sparq:"advanced,label=TX Level,widget=number,min=0,max=100,unit=%"`
	ModemRXInvert         bool   `ini:"Modem.RXInvert"         sparq:"advanced,label=RX Invert,widget=toggle"`
	ModemTXInvert         bool   `ini:"Modem.TXInvert"         sparq:"advanced,label=TX Invert,widget=toggle"`
	ModemPTTInvert        bool   `ini:"Modem.PTTInvert"        sparq:"advanced,label=PTT Invert,widget=toggle"`
	ModemTXDelay          int    `ini:"Modem.TXDelay"          sparq:"advanced,label=TX Delay,widget=number,min=0,max=500,unit=ms"`
	ModemTXHang           int    `ini:"Modem.TXHang"           sparq:"advanced,label=TX Hang,widget=number,min=0,max=60,unit=s"`
	ModemRXFrequency      int    `ini:"Modem.RXFrequency"      sparq:"advanced,label=Modem RX Frequency,widget=frequency,unit=Hz"`
	ModemTXFrequency      int    `ini:"Modem.TXFrequency"      sparq:"advanced,label=Modem TX Frequency,widget=frequency,unit=Hz"`
	ModemEnableDebug      bool   `ini:"Modem.EnableDebug"      sparq:"advanced,label=Debug,widget=toggle"`
	ModemOscillatorOffset int    `ini:"Modem.OscillatorOffset" sparq:"advanced,label=Oscillator Offset,widget=number,min=-100,max=100,unit=ppm"`
	ModemUARTSpeed        int    `ini:"Modem.UARTSpeed"        sparq:"advanced,label=UART Speed,widget=number,min=9600,max=921600"`
	ModemTrxAddress       string `ini:"Modem.TrxAddress"       sparq:"advanced,label=Transceiver Address,widget=host"`

	DStarEnable bool   `ini:"D-Star.Enable" sparq:"simple,label=D-Star Enable,widget=toggle"`
	DStarModule string `ini:"D-Star.Module" sparq:"advanced,label=D-Star Module,pattern=^[A-Z]$"`

	DMREnable           bool   `ini:"DMR.Enable"           sparq:"simple,label=DMR Enable,widget=toggle"`
	DMRBeacons          bool   `ini:"DMR.Beacons"          sparq:"advanced,label=Beacons,widget=toggle"`
	DMRId               int    `ini:"DMR.Id"               sparq:"advanced,label=DMR Id (override),widget=number,min=0,max=9999999"`
	DMRColorCode        int    `ini:"DMR.ColorCode"        sparq:"advanced,label=Color Code,widget=number,min=0,max=15"`
	DMREmbeddedLCOnly   bool   `ini:"DMR.EmbeddedLCOnly"   sparq:"advanced,label=Embedded LC Only,widget=toggle"`
	DMRDumpTAData       bool   `ini:"DMR.DumpTAData"       sparq:"advanced,label=Dump TA Data,widget=toggle"`
	DMRModeHang         int    `ini:"DMR.ModeHang"         sparq:"advanced,label=DMR Mode Hang,widget=number,min=0,max=3600,unit=s"`
	DMRSelfOnly         bool   `ini:"DMR.SelfOnly"         sparq:"advanced,label=Self Only,widget=toggle"`
	DMRBlackList        string `ini:"DMR.BlackList"        sparq:"advanced,label=Black List"`
	DMRWhiteList        string `ini:"DMR.WhiteList"        sparq:"advanced,label=White List"`
	DMRSlot1TGWhiteList string `ini:"DMR.Slot1TGWhiteList" sparq:"advanced,label=Slot 1 TG White List"`
	DMRSlot2TGWhiteList string `ini:"DMR.Slot2TGWhiteList" sparq:"advanced,label=Slot 2 TG White List"`
	DMRCallHang         int    `ini:"DMR.CallHang"         sparq:"advanced,label=Call Hang,widget=number,min=0,max=60,unit=s"`

	YSFEnable        bool `ini:"System Fusion.Enable"        sparq:"simple,label=System Fusion Enable,widget=toggle"`
	YSFLowDeviation  bool `ini:"System Fusion.LowDeviation"  sparq:"advanced,label=Low Deviation,widget=toggle"`
	YSFRemoteGateway bool `ini:"System Fusion.RemoteGateway" sparq:"advanced,label=Remote Gateway,widget=toggle"`
	YSFModeHang      int  `ini:"System Fusion.ModeHang"      sparq:"advanced,label=YSF Mode Hang,widget=number,min=0,max=3600,unit=s"`
	YSFSelfOnly      bool `ini:"System Fusion.SelfOnly"      sparq:"advanced,label=YSF Self Only,widget=toggle"`

	P25Enable           bool `ini:"P25.Enable"           sparq:"simple,label=P25 Enable,widget=toggle"`
	P25NAC              int  `ini:"P25.NAC"              sparq:"advanced,label=NAC,widget=number,min=0,max=4095"`
	P25OverrideUIDCheck bool `ini:"P25.OverrideUIDCheck" sparq:"advanced,label=Override UID Check,widget=toggle"`
	P25SelfOnly         bool `ini:"P25.SelfOnly"         sparq:"advanced,label=P25 Self Only,widget=toggle"`
	P25RemoteGateway    bool `ini:"P25.RemoteGateway"    sparq:"advanced,label=P25 Remote Gateway,widget=toggle"`
	P25ModeHang         int  `ini:"P25.ModeHang"         sparq:"advanced,label=P25 Mode Hang,widget=number,min=0,max=3600,unit=s"`

	NXDNEnable        bool `ini:"NXDN.Enable"        sparq:"simple,label=NXDN Enable,widget=toggle"`
	NXDNRAN           int  `ini:"NXDN.RAN"           sparq:"advanced,label=RAN,widget=number,min=0,max=63"`
	NXDNSelfOnly      bool `ini:"NXDN.SelfOnly"      sparq:"advanced,label=NXDN Self Only,widget=toggle"`
	NXDNRemoteGateway bool `ini:"NXDN.RemoteGateway" sparq:"advanced,label=NXDN Remote Gateway,widget=toggle"`
	NXDNModeHang      int  `ini:"NXDN.ModeHang"      sparq:"advanced,label=NXDN Mode Hang,widget=number,min=0,max=3600,unit=s"`

	M17Enable           bool `ini:"M17.Enable"           sparq:"simple,label=M17 Enable,widget=toggle"`
	M17CAN              int  `ini:"M17.CAN"              sparq:"advanced,label=CAN,widget=number,min=0,max=15"`
	M17AllowEncryption  bool `ini:"M17.AllowEncryption"  sparq:"advanced,label=Allow Encryption,widget=toggle"`
	M17SelfOnly         bool `ini:"M17.SelfOnly"         sparq:"advanced,label=M17 Self Only,widget=toggle"`
	M17RemoteGateway    bool `ini:"M17.RemoteGateway"    sparq:"advanced,label=M17 Remote Gateway,widget=toggle"`
	M17ModeHang         int  `ini:"M17.ModeHang"         sparq:"advanced,label=M17 Mode Hang,widget=number,min=0,max=3600,unit=s"`

	POCSAGEnable    bool `ini:"POCSAG.Enable"    sparq:"simple,label=POCSAG Enable,widget=toggle"`
	POCSAGFrequency int  `ini:"POCSAG.Frequency" sparq:"advanced,label=POCSAG Frequency,widget=frequency,unit=Hz"`

	FMEnable bool `ini:"FM.Enable" sparq:"simple,label=FM Enable,widget=toggle"`

	DStarNetEnable         bool   `ini:"D-Star Network.Enable"         sparq:"simple,label=D-Star Network Enable,widget=toggle"`
	DStarNetGatewayAddress string `ini:"D-Star Network.GatewayAddress" sparq:"advanced,label=D-Star Gateway Address,widget=host"`
	DStarNetGatewayPort    int    `ini:"D-Star Network.GatewayPort"    sparq:"advanced,label=D-Star Gateway Port,widget=port,min=1,max=65535"`
	DStarNetLocalAddress   string `ini:"D-Star Network.LocalAddress"   sparq:"advanced,label=D-Star Local Address,widget=host"`
	DStarNetLocalPort      int    `ini:"D-Star Network.LocalPort"      sparq:"advanced,label=D-Star Local Port,widget=port,min=1,max=65535"`
	DStarNetModeHang       int    `ini:"D-Star Network.ModeHang"       sparq:"advanced,label=D-Star Net Mode Hang,widget=number,min=0,max=3600,unit=s"`
	DStarNetDebug          bool   `ini:"D-Star Network.Debug"          sparq:"advanced,label=D-Star Net Debug,widget=toggle"`

	DMRNetEnable   bool   `ini:"DMR Network.Enable"   sparq:"simple,label=DMR Network Enable,widget=toggle"`
	DMRNetAddress  string `ini:"DMR Network.Address"  sparq:"advanced,label=DMR Net Address,widget=host"`
	DMRNetPort     int    `ini:"DMR Network.Port"     sparq:"advanced,label=DMR Net Port,widget=port,min=1,max=65535"`
	DMRNetLocal    int    `ini:"DMR Network.Local"    sparq:"advanced,label=DMR Net Local Port,widget=port,min=1,max=65535"`
	DMRNetJitter   int    `ini:"DMR Network.Jitter"   sparq:"advanced,label=DMR Net Jitter,widget=number,min=0,max=2000,unit=ms"`
	DMRNetPassword string `ini:"DMR Network.Password" sparq:"advanced,label=DMR Net Password,widget=secret,secret=true"`
	DMRNetSlot1    bool   `ini:"DMR Network.Slot1"    sparq:"advanced,label=Slot 1,widget=toggle"`
	DMRNetSlot2    bool   `ini:"DMR Network.Slot2"    sparq:"advanced,label=Slot 2,widget=toggle"`
	DMRNetModeHang int    `ini:"DMR Network.ModeHang" sparq:"advanced,label=DMR Net Mode Hang,widget=number,min=0,max=3600,unit=s"`
	DMRNetDebug    bool   `ini:"DMR Network.Debug"    sparq:"advanced,label=DMR Net Debug,widget=toggle"`

	YSFNetEnable         bool   `ini:"System Fusion Network.Enable"         sparq:"simple,label=YSF Network Enable,widget=toggle"`
	YSFNetLocalAddress   string `ini:"System Fusion Network.LocalAddress"   sparq:"advanced,label=YSF Local Address,widget=host"`
	YSFNetLocalPort      int    `ini:"System Fusion Network.LocalPort"      sparq:"advanced,label=YSF Local Port,widget=port,min=1,max=65535"`
	YSFNetGatewayAddress string `ini:"System Fusion Network.GatewayAddress" sparq:"advanced,label=YSF Gateway Address,widget=host"`
	YSFNetGatewayPort    int    `ini:"System Fusion Network.GatewayPort"    sparq:"advanced,label=YSF Gateway Port,widget=port,min=1,max=65535"`
	YSFNetModeHang       int    `ini:"System Fusion Network.ModeHang"       sparq:"advanced,label=YSF Net Mode Hang,widget=number,min=0,max=3600,unit=s"`
	YSFNetDebug          bool   `ini:"System Fusion Network.Debug"          sparq:"advanced,label=YSF Net Debug,widget=toggle"`

	P25NetEnable         bool   `ini:"P25 Network.Enable"         sparq:"simple,label=P25 Network Enable,widget=toggle"`
	P25NetGatewayAddress string `ini:"P25 Network.GatewayAddress" sparq:"advanced,label=P25 Gateway Address,widget=host"`
	P25NetGatewayPort    int    `ini:"P25 Network.GatewayPort"    sparq:"advanced,label=P25 Gateway Port,widget=port,min=1,max=65535"`
	P25NetLocalPort      int    `ini:"P25 Network.LocalPort"      sparq:"advanced,label=P25 Local Port,widget=port,min=1,max=65535"`
	P25NetModeHang       int    `ini:"P25 Network.ModeHang"       sparq:"advanced,label=P25 Net Mode Hang,widget=number,min=0,max=3600,unit=s"`
	P25NetDebug          bool   `ini:"P25 Network.Debug"          sparq:"advanced,label=P25 Net Debug,widget=toggle"`

	NXDNNetEnable         bool   `ini:"NXDN Network.Enable"         sparq:"simple,label=NXDN Network Enable,widget=toggle"`
	NXDNNetLocalAddress   string `ini:"NXDN Network.LocalAddress"   sparq:"advanced,label=NXDN Local Address,widget=host"`
	NXDNNetLocalPort      int    `ini:"NXDN Network.LocalPort"      sparq:"advanced,label=NXDN Local Port,widget=port,min=1,max=65535"`
	NXDNNetGatewayAddress string `ini:"NXDN Network.GatewayAddress" sparq:"advanced,label=NXDN Gateway Address,widget=host"`
	NXDNNetGatewayPort    int    `ini:"NXDN Network.GatewayPort"    sparq:"advanced,label=NXDN Gateway Port,widget=port,min=1,max=65535"`
	NXDNNetModeHang       int    `ini:"NXDN Network.ModeHang"       sparq:"advanced,label=NXDN Net Mode Hang,widget=number,min=0,max=3600,unit=s"`
	NXDNNetDebug          bool   `ini:"NXDN Network.Debug"          sparq:"advanced,label=NXDN Net Debug,widget=toggle"`

	M17NetEnable         bool   `ini:"M17 Network.Enable"         sparq:"simple,label=M17 Network Enable,widget=toggle"`
	M17NetLocalAddress   string `ini:"M17 Network.LocalAddress"   sparq:"advanced,label=M17 Local Address,widget=host"`
	M17NetLocalPort      int    `ini:"M17 Network.LocalPort"      sparq:"advanced,label=M17 Local Port,widget=port,min=1,max=65535"`
	M17NetGatewayAddress string `ini:"M17 Network.GatewayAddress" sparq:"advanced,label=M17 Gateway Address,widget=host"`
	M17NetGatewayPort    int    `ini:"M17 Network.GatewayPort"    sparq:"advanced,label=M17 Gateway Port,widget=port,min=1,max=65535"`
	M17NetModeHang       int    `ini:"M17 Network.ModeHang"       sparq:"advanced,label=M17 Net Mode Hang,widget=number,min=0,max=3600,unit=s"`
	M17NetDebug          bool   `ini:"M17 Network.Debug"          sparq:"advanced,label=M17 Net Debug,widget=toggle"`

	POCSAGNetEnable         bool   `ini:"POCSAG Network.Enable"         sparq:"simple,label=POCSAG Network Enable,widget=toggle"`
	POCSAGNetLocalAddress   string `ini:"POCSAG Network.LocalAddress"   sparq:"advanced,label=POCSAG Local Address,widget=host"`
	POCSAGNetLocalPort      int    `ini:"POCSAG Network.LocalPort"      sparq:"advanced,label=POCSAG Local Port,widget=port,min=1,max=65535"`
	POCSAGNetGatewayAddress string `ini:"POCSAG Network.GatewayAddress" sparq:"advanced,label=POCSAG Gateway Address,widget=host"`
	POCSAGNetGatewayPort    int    `ini:"POCSAG Network.GatewayPort"    sparq:"advanced,label=POCSAG Gateway Port,widget=port,min=1,max=65535"`
	POCSAGNetModeHang       int    `ini:"POCSAG Network.ModeHang"       sparq:"advanced,label=POCSAG Net Mode Hang,widget=number,min=0,max=3600,unit=s"`
	POCSAGNetDebug          bool   `ini:"POCSAG Network.Debug"          sparq:"advanced,label=POCSAG Net Debug,widget=toggle"`

	OLEDType       int  `ini:"OLED.Type"       sparq:"advanced,label=OLED Type,widget=number,min=0,max=10"`
	OLEDBrightness int  `ini:"OLED.Brightness" sparq:"advanced,label=OLED Brightness,widget=number,min=0,max=255"`
	OLEDInvert     bool `ini:"OLED.Invert"     sparq:"advanced,label=OLED Invert,widget=toggle"`
	OLEDScroll     bool `ini:"OLED.Scroll"     sparq:"advanced,label=OLED Scroll,widget=toggle"`
	OLEDRotate     bool `ini:"OLED.Rotate"     sparq:"advanced,label=OLED Rotate,widget=toggle"`

	NextionPort       string `ini:"Nextion.Port"       sparq:"advanced,label=Nextion Port,widget=path"`
	NextionBrightness int    `ini:"Nextion.Brightness" sparq:"advanced,label=Nextion Brightness,widget=number,min=0,max=100"`

	HD44780Rows    int    `ini:"HD44780.Rows"    sparq:"advanced,label=HD44780 Rows,widget=number,min=1,max=4"`
	HD44780Columns int    `ini:"HD44780.Columns" sparq:"advanced,label=HD44780 Columns,widget=number,min=8,max=40"`
	HD44780Pins    string `ini:"HD44780.Pins"    sparq:"advanced,label=HD44780 Pins"`

	TFTSerialPort       string `ini:"TFT Serial.Port"       sparq:"advanced,label=TFT Serial Port,widget=path"`
	TFTSerialBrightness int    `ini:"TFT Serial.Brightness" sparq:"advanced,label=TFT Serial Brightness,widget=number,min=0,max=100"`

	LCDprocAddress string `ini:"LCDproc.Address" sparq:"advanced,label=LCDproc Address,widget=host"`
	LCDprocPort    int    `ini:"LCDproc.Port"    sparq:"advanced,label=LCDproc Port,widget=port,min=1,max=65535"`
}

func (MMDVMHost) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "mmdvmhost",
		Label:   "MMDVMHost",
		INIPath: "/etc/mmdvmhost",
		Restart: RestartGroup,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "Callsign", Section: "General", Label: "Callsign", Type: TypeString, Widget: WidgetText, Help: "Your amateur radio callsign", Pattern: `^[A-Z0-9]{3,10}$`, Shared: "callsign", Simple: true, Required: true},
				{Name: "id", INIKey: "Id", Section: "General", Label: "DMR ID", Type: TypeInt, Widget: WidgetNumber, Help: "Your DMR/CCS7 ID", Min: mmdvmFloat(1), Max: mmdvmFloat(9999999), Shared: "dmr_id", Simple: true, Required: true},
				{Name: "timeout", INIKey: "Timeout", Section: "General", Label: "Timeout", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "duplex", INIKey: "Duplex", Section: "General", Label: "Duplex", Type: TypeBool, Widget: WidgetToggle, Help: "Simplex or duplex hotspot", Simple: true},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "General", Label: "Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "rf_mode_hang", INIKey: "RFModeHang", Section: "General", Label: "RF Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "net_mode_hang", INIKey: "NetModeHang", Section: "General", Label: "Net Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "display", INIKey: "Display", Section: "General", Label: "Display", Type: TypeEnum, Widget: WidgetSelect, Help: "Attached display driver", Enum: []string{"None", "TFT Serial", "Nextion", "HD44780", "OLED", "LCDproc", "CAST"}, Simple: true},
				{Name: "daemon", INIKey: "Daemon", Section: "General", Label: "Run as Daemon", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Info", Label: "Info", Fields: []FieldDescriptor{
				{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Info", Label: "RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Min: mmdvmFloat(1000000), Max: mmdvmFloat(1300000000), Unit: "Hz", Simple: true, Required: true},
				{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Info", Label: "TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Min: mmdvmFloat(1000000), Max: mmdvmFloat(1300000000), Unit: "Hz", Simple: true, Required: true},
				{Name: "power", INIKey: "Power", Section: "Info", Label: "Power", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100), Unit: "W", Simple: true},
				{Name: "latitude", INIKey: "Latitude", Section: "Info", Label: "Latitude", Type: TypeFloat, Widget: WidgetNumber, Min: mmdvmFloat(-90), Max: mmdvmFloat(90), Simple: true},
				{Name: "longitude", INIKey: "Longitude", Section: "Info", Label: "Longitude", Type: TypeFloat, Widget: WidgetNumber, Min: mmdvmFloat(-180), Max: mmdvmFloat(180), Simple: true},
				{Name: "height", INIKey: "Height", Section: "Info", Label: "Height", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(8849), Unit: "m"},
				{Name: "location", INIKey: "Location", Section: "Info", Label: "Location", Type: TypeString, Widget: WidgetText, Help: "Town and grid square", Simple: true},
				{Name: "description", INIKey: "Description", Section: "Info", Label: "Description", Type: TypeString, Widget: WidgetText, Simple: true},
				{Name: "url", INIKey: "URL", Section: "Info", Label: "URL", Type: TypeString, Widget: WidgetURL, Simple: true},
			}},
			{Name: "Log", Label: "Log", Fields: []FieldDescriptor{
				{Name: "display_level", INIKey: "DisplayLevel", Section: "Log", Label: "Display Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_level", INIKey: "FileLevel", Section: "Log", Label: "File Log Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(6)},
				{Name: "file_path", INIKey: "FilePath", Section: "Log", Label: "Log Path", Type: TypeString, Widget: WidgetPath, Shared: "log_path"},
				{Name: "file_root", INIKey: "FileRoot", Section: "Log", Label: "Log Root", Type: TypeString, Widget: WidgetText},
				{Name: "file_rotate", INIKey: "FileRotate", Section: "Log", Label: "Rotate Log", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "CW Id", Label: "CW Id", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "CW Id", Label: "CW Id Enable", Type: TypeBool, Widget: WidgetToggle},
				{Name: "time", INIKey: "Time", Section: "CW Id", Label: "CW Id Time", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(240), Unit: "min"},
			}},
			{Name: "Modem", Label: "Modem", Fields: []FieldDescriptor{
				{Name: "port", INIKey: "Port", Section: "Modem", Label: "Modem Port", Type: TypeString, Widget: WidgetPath, Pattern: `^(/dev/|modem|null).+$`, Shared: "modem_port", Required: true},
				{Name: "protocol", INIKey: "Protocol", Section: "Modem", Label: "Modem Protocol", Type: TypeEnum, Widget: WidgetSelect, Enum: []string{"uart", "i2c", "udp"}},
				{Name: "rx_offset", INIKey: "RXOffset", Section: "Modem", Label: "RX Offset", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(-10000), Max: mmdvmFloat(10000), Unit: "Hz"},
				{Name: "tx_offset", INIKey: "TXOffset", Section: "Modem", Label: "TX Offset", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(-10000), Max: mmdvmFloat(10000), Unit: "Hz"},
				{Name: "rx_dc_offset", INIKey: "RXDCOffset", Section: "Modem", Label: "RX DC Offset", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(-128), Max: mmdvmFloat(127)},
				{Name: "tx_dc_offset", INIKey: "TXDCOffset", Section: "Modem", Label: "TX DC Offset", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(-128), Max: mmdvmFloat(127)},
				{Name: "rf_level", INIKey: "RFLevel", Section: "Modem", Label: "RF Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100), Unit: "%"},
				{Name: "rx_level", INIKey: "RXLevel", Section: "Modem", Label: "RX Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100), Unit: "%"},
				{Name: "tx_level", INIKey: "TXLevel", Section: "Modem", Label: "TX Level", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100), Unit: "%"},
				{Name: "rx_invert", INIKey: "RXInvert", Section: "Modem", Label: "RX Invert", Type: TypeBool, Widget: WidgetToggle},
				{Name: "tx_invert", INIKey: "TXInvert", Section: "Modem", Label: "TX Invert", Type: TypeBool, Widget: WidgetToggle},
				{Name: "ptt_invert", INIKey: "PTTInvert", Section: "Modem", Label: "PTT Invert", Type: TypeBool, Widget: WidgetToggle},
				{Name: "tx_delay", INIKey: "TXDelay", Section: "Modem", Label: "TX Delay", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(500), Unit: "ms"},
				{Name: "tx_hang", INIKey: "TXHang", Section: "Modem", Label: "TX Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(60), Unit: "s"},
				{Name: "rx_frequency", INIKey: "RXFrequency", Section: "Modem", Label: "Modem RX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
				{Name: "tx_frequency", INIKey: "TXFrequency", Section: "Modem", Label: "Modem TX Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
				{Name: "enable_debug", INIKey: "EnableDebug", Section: "Modem", Label: "Debug", Type: TypeBool, Widget: WidgetToggle},
				{Name: "oscillator_offset", INIKey: "OscillatorOffset", Section: "Modem", Label: "Oscillator Offset", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(-100), Max: mmdvmFloat(100), Unit: "ppm"},
				{Name: "uart_speed", INIKey: "UARTSpeed", Section: "Modem", Label: "UART Speed", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(9600), Max: mmdvmFloat(921600)},
				{Name: "trx_address", INIKey: "TrxAddress", Section: "Modem", Label: "Transceiver Address", Type: TypeString, Widget: WidgetHost},
			}},
			{Name: "D-Star", Label: "D-Star", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "D-Star", Label: "D-Star Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "module", INIKey: "Module", Section: "D-Star", Label: "D-Star Module", Type: TypeString, Widget: WidgetText, Pattern: `^[A-Z]$`},
			}},
			{Name: "DMR", Label: "DMR", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "DMR", Label: "DMR Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "beacons", INIKey: "Beacons", Section: "DMR", Label: "Beacons", Type: TypeBool, Widget: WidgetToggle},
				{Name: "id", INIKey: "Id", Section: "DMR", Label: "DMR Id (override)", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(9999999)},
				{Name: "color_code", INIKey: "ColorCode", Section: "DMR", Label: "Color Code", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(15)},
				{Name: "embedded_lc_only", INIKey: "EmbeddedLCOnly", Section: "DMR", Label: "Embedded LC Only", Type: TypeBool, Widget: WidgetToggle},
				{Name: "dump_ta_data", INIKey: "DumpTAData", Section: "DMR", Label: "Dump TA Data", Type: TypeBool, Widget: WidgetToggle},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "DMR", Label: "DMR Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "self_only", INIKey: "SelfOnly", Section: "DMR", Label: "Self Only", Type: TypeBool, Widget: WidgetToggle},
				{Name: "black_list", INIKey: "BlackList", Section: "DMR", Label: "Black List", Type: TypeString, Widget: WidgetText},
				{Name: "white_list", INIKey: "WhiteList", Section: "DMR", Label: "White List", Type: TypeString, Widget: WidgetText},
				{Name: "slot1_tg_white_list", INIKey: "Slot1TGWhiteList", Section: "DMR", Label: "Slot 1 TG White List", Type: TypeString, Widget: WidgetText},
				{Name: "slot2_tg_white_list", INIKey: "Slot2TGWhiteList", Section: "DMR", Label: "Slot 2 TG White List", Type: TypeString, Widget: WidgetText},
				{Name: "call_hang", INIKey: "CallHang", Section: "DMR", Label: "Call Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(60), Unit: "s"},
			}},
			{Name: "System Fusion", Label: "System Fusion", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "System Fusion", Label: "System Fusion Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "low_deviation", INIKey: "LowDeviation", Section: "System Fusion", Label: "Low Deviation", Type: TypeBool, Widget: WidgetToggle},
				{Name: "remote_gateway", INIKey: "RemoteGateway", Section: "System Fusion", Label: "Remote Gateway", Type: TypeBool, Widget: WidgetToggle},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "System Fusion", Label: "YSF Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "self_only", INIKey: "SelfOnly", Section: "System Fusion", Label: "YSF Self Only", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "P25", Label: "P25", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "P25", Label: "P25 Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "nac", INIKey: "NAC", Section: "P25", Label: "NAC", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(4095)},
				{Name: "override_uid_check", INIKey: "OverrideUIDCheck", Section: "P25", Label: "Override UID Check", Type: TypeBool, Widget: WidgetToggle},
				{Name: "self_only", INIKey: "SelfOnly", Section: "P25", Label: "P25 Self Only", Type: TypeBool, Widget: WidgetToggle},
				{Name: "remote_gateway", INIKey: "RemoteGateway", Section: "P25", Label: "P25 Remote Gateway", Type: TypeBool, Widget: WidgetToggle},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "P25", Label: "P25 Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
			}},
			{Name: "NXDN", Label: "NXDN", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "NXDN", Label: "NXDN Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "ran", INIKey: "RAN", Section: "NXDN", Label: "RAN", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(63)},
				{Name: "self_only", INIKey: "SelfOnly", Section: "NXDN", Label: "NXDN Self Only", Type: TypeBool, Widget: WidgetToggle},
				{Name: "remote_gateway", INIKey: "RemoteGateway", Section: "NXDN", Label: "NXDN Remote Gateway", Type: TypeBool, Widget: WidgetToggle},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "NXDN", Label: "NXDN Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
			}},
			{Name: "M17", Label: "M17", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "M17", Label: "M17 Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "can", INIKey: "CAN", Section: "M17", Label: "CAN", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(15)},
				{Name: "allow_encryption", INIKey: "AllowEncryption", Section: "M17", Label: "Allow Encryption", Type: TypeBool, Widget: WidgetToggle},
				{Name: "self_only", INIKey: "SelfOnly", Section: "M17", Label: "M17 Self Only", Type: TypeBool, Widget: WidgetToggle},
				{Name: "remote_gateway", INIKey: "RemoteGateway", Section: "M17", Label: "M17 Remote Gateway", Type: TypeBool, Widget: WidgetToggle},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "M17", Label: "M17 Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
			}},
			{Name: "POCSAG", Label: "POCSAG", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "POCSAG", Label: "POCSAG Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "frequency", INIKey: "Frequency", Section: "POCSAG", Label: "POCSAG Frequency", Type: TypeInt, Widget: WidgetFrequency, Unit: "Hz"},
			}},
			{Name: "FM", Label: "FM", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "FM", Label: "FM Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
			}},
			{Name: "D-Star Network", Label: "D-Star Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "D-Star Network", Label: "D-Star Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "gateway_address", INIKey: "GatewayAddress", Section: "D-Star Network", Label: "D-Star Gateway Address", Type: TypeString, Widget: WidgetHost},
				{Name: "gateway_port", INIKey: "GatewayPort", Section: "D-Star Network", Label: "D-Star Gateway Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local_address", INIKey: "LocalAddress", Section: "D-Star Network", Label: "D-Star Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "D-Star Network", Label: "D-Star Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "D-Star Network", Label: "D-Star Net Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "D-Star Network", Label: "D-Star Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "DMR Network", Label: "DMR Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "DMR Network", Label: "DMR Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "address", INIKey: "Address", Section: "DMR Network", Label: "DMR Net Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "DMR Network", Label: "DMR Net Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local", INIKey: "Local", Section: "DMR Network", Label: "DMR Net Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "jitter", INIKey: "Jitter", Section: "DMR Network", Label: "DMR Net Jitter", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(2000), Unit: "ms"},
				{Name: "password", INIKey: "Password", Section: "DMR Network", Label: "DMR Net Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
				{Name: "slot1", INIKey: "Slot1", Section: "DMR Network", Label: "Slot 1", Type: TypeBool, Widget: WidgetToggle},
				{Name: "slot2", INIKey: "Slot2", Section: "DMR Network", Label: "Slot 2", Type: TypeBool, Widget: WidgetToggle},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "DMR Network", Label: "DMR Net Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "DMR Network", Label: "DMR Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "System Fusion Network", Label: "System Fusion Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "System Fusion Network", Label: "YSF Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "local_address", INIKey: "LocalAddress", Section: "System Fusion Network", Label: "YSF Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "System Fusion Network", Label: "YSF Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "gateway_address", INIKey: "GatewayAddress", Section: "System Fusion Network", Label: "YSF Gateway Address", Type: TypeString, Widget: WidgetHost},
				{Name: "gateway_port", INIKey: "GatewayPort", Section: "System Fusion Network", Label: "YSF Gateway Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "System Fusion Network", Label: "YSF Net Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "System Fusion Network", Label: "YSF Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "P25 Network", Label: "P25 Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "P25 Network", Label: "P25 Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "gateway_address", INIKey: "GatewayAddress", Section: "P25 Network", Label: "P25 Gateway Address", Type: TypeString, Widget: WidgetHost},
				{Name: "gateway_port", INIKey: "GatewayPort", Section: "P25 Network", Label: "P25 Gateway Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "local_port", INIKey: "LocalPort", Section: "P25 Network", Label: "P25 Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "P25 Network", Label: "P25 Net Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "P25 Network", Label: "P25 Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "NXDN Network", Label: "NXDN Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "NXDN Network", Label: "NXDN Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "local_address", INIKey: "LocalAddress", Section: "NXDN Network", Label: "NXDN Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "NXDN Network", Label: "NXDN Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "gateway_address", INIKey: "GatewayAddress", Section: "NXDN Network", Label: "NXDN Gateway Address", Type: TypeString, Widget: WidgetHost},
				{Name: "gateway_port", INIKey: "GatewayPort", Section: "NXDN Network", Label: "NXDN Gateway Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "NXDN Network", Label: "NXDN Net Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "NXDN Network", Label: "NXDN Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "M17 Network", Label: "M17 Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "M17 Network", Label: "M17 Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "local_address", INIKey: "LocalAddress", Section: "M17 Network", Label: "M17 Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "M17 Network", Label: "M17 Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "gateway_address", INIKey: "GatewayAddress", Section: "M17 Network", Label: "M17 Gateway Address", Type: TypeString, Widget: WidgetHost},
				{Name: "gateway_port", INIKey: "GatewayPort", Section: "M17 Network", Label: "M17 Gateway Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "M17 Network", Label: "M17 Net Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "M17 Network", Label: "M17 Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "POCSAG Network", Label: "POCSAG Network", Fields: []FieldDescriptor{
				{Name: "enable", INIKey: "Enable", Section: "POCSAG Network", Label: "POCSAG Network Enable", Type: TypeBool, Widget: WidgetToggle, Simple: true},
				{Name: "local_address", INIKey: "LocalAddress", Section: "POCSAG Network", Label: "POCSAG Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "LocalPort", Section: "POCSAG Network", Label: "POCSAG Local Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "gateway_address", INIKey: "GatewayAddress", Section: "POCSAG Network", Label: "POCSAG Gateway Address", Type: TypeString, Widget: WidgetHost},
				{Name: "gateway_port", INIKey: "GatewayPort", Section: "POCSAG Network", Label: "POCSAG Gateway Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
				{Name: "mode_hang", INIKey: "ModeHang", Section: "POCSAG Network", Label: "POCSAG Net Mode Hang", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(3600), Unit: "s"},
				{Name: "debug", INIKey: "Debug", Section: "POCSAG Network", Label: "POCSAG Net Debug", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "OLED", Label: "OLED", Fields: []FieldDescriptor{
				{Name: "type", INIKey: "Type", Section: "OLED", Label: "OLED Type", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(10)},
				{Name: "brightness", INIKey: "Brightness", Section: "OLED", Label: "OLED Brightness", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(255)},
				{Name: "invert", INIKey: "Invert", Section: "OLED", Label: "OLED Invert", Type: TypeBool, Widget: WidgetToggle},
				{Name: "scroll", INIKey: "Scroll", Section: "OLED", Label: "OLED Scroll", Type: TypeBool, Widget: WidgetToggle},
				{Name: "rotate", INIKey: "Rotate", Section: "OLED", Label: "OLED Rotate", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Nextion", Label: "Nextion", Fields: []FieldDescriptor{
				{Name: "port", INIKey: "Port", Section: "Nextion", Label: "Nextion Port", Type: TypeString, Widget: WidgetPath},
				{Name: "brightness", INIKey: "Brightness", Section: "Nextion", Label: "Nextion Brightness", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100)},
			}},
			{Name: "HD44780", Label: "HD44780", Fields: []FieldDescriptor{
				{Name: "rows", INIKey: "Rows", Section: "HD44780", Label: "HD44780 Rows", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(1), Max: mmdvmFloat(4)},
				{Name: "columns", INIKey: "Columns", Section: "HD44780", Label: "HD44780 Columns", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(8), Max: mmdvmFloat(40)},
				{Name: "pins", INIKey: "Pins", Section: "HD44780", Label: "HD44780 Pins", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "TFT Serial", Label: "TFT Serial", Fields: []FieldDescriptor{
				{Name: "port", INIKey: "Port", Section: "TFT Serial", Label: "TFT Serial Port", Type: TypeString, Widget: WidgetPath},
				{Name: "brightness", INIKey: "Brightness", Section: "TFT Serial", Label: "TFT Serial Brightness", Type: TypeInt, Widget: WidgetNumber, Min: mmdvmFloat(0), Max: mmdvmFloat(100)},
			}},
			{Name: "LCDproc", Label: "LCDproc", Fields: []FieldDescriptor{
				{Name: "address", INIKey: "Address", Section: "LCDproc", Label: "LCDproc Address", Type: TypeString, Widget: WidgetHost},
				{Name: "port", INIKey: "Port", Section: "LCDproc", Label: "LCDproc Port", Type: TypeInt, Widget: WidgetPort, Min: mmdvmFloat(1), Max: mmdvmFloat(65535)},
			}},
		},
	}
}

// mmdvmFloat returns a pointer to the passed float; used by hand-rolled
// Descriptor() builders in the Agent A daemon files (mmdvmhost, dmrgateway,
// ysfgateway, p25gateway, nxdngateway, dgidgateway, dapnetgateway). Agent D's
// reflection walker will supersede these builders.
func mmdvmFloat(v float64) *float64 { return &v }

func init() { Register(MMDVMHost{}) }
