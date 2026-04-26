package schema

// DStarRepeater is a flat key=value file. Virtual sections group fields for
// the form renderer. Actual INI Section is always "" (empty) for the codec.
type DStarRepeater struct {
	Callsign       string `ini:"callsign"       sparq:"simple,label=Callsign,shared=callsign,required=true"`
	Gateway        string `ini:"gateway"        sparq:"simple,label=Gateway,shared=callsign"`
	Mode           int    `ini:"mode"           sparq:"advanced,label=Mode,widget=number"`
	Ack            int    `ini:"ack"            sparq:"advanced,label=Ack,widget=number"`
	Restriction    int    `ini:"restriction"    sparq:"advanced,label=Restriction,widget=toggle,min=0,max=1"`
	Rpt1Validation int    `ini:"rpt1Validation" sparq:"advanced,label=RPT1 Validation,widget=toggle,min=0,max=1"`
	DTMFBlanking   int    `ini:"dtmfBlanking"   sparq:"advanced,label=DTMF Blanking,widget=toggle,min=0,max=1"`
	ErrorReply     int    `ini:"errorReply"     sparq:"advanced,label=Error Reply,widget=toggle,min=0,max=1"`

	GatewayAddress string `ini:"gatewayAddress" sparq:"advanced,label=Gateway Address,widget=host"`
	GatewayPort    int    `ini:"gatewayPort"    sparq:"advanced,label=Gateway Port,widget=port,min=1,max=65535"`
	LocalAddress   string `ini:"localAddress"   sparq:"advanced,label=Local Address,widget=host"`
	LocalPort      int    `ini:"localPort"      sparq:"advanced,label=Local Port,widget=port,min=1,max=65535"`
	NetworkName    string `ini:"networkName"    sparq:"advanced,label=Network Name"`

	ModemType string `ini:"modemType" sparq:"simple,label=Modem Type,widget=select,enum=MMDVM|DVAP|DVRPTR|DVMEGA"`
	MMDVMPort string `ini:"mmdvmPort" sparq:"simple,label=MMDVM Port,widget=path,shared=modem_port"`

	ControllerType string `ini:"controllerType" sparq:"advanced,label=Controller Type"`
	SerialConfig   int    `ini:"serialConfig"   sparq:"advanced,label=Serial Config,widget=number"`
	PTTInvert      int    `ini:"pttInvert"      sparq:"advanced,label=PTT Invert,widget=toggle,min=0,max=1"`

	Timeout        int    `ini:"timeout"        sparq:"advanced,label=Timeout,unit=s"`
	AckTime        int    `ini:"ackTime"        sparq:"advanced,label=Ack Time,unit=ms"`
	BeaconTime     int    `ini:"beaconTime"     sparq:"advanced,label=Beacon Time,unit=s"`
	BeaconText     string `ini:"beaconText"   sparq:"advanced,label=Beacon Text"`
	BeaconVoice    int    `ini:"beaconVoice"    sparq:"advanced,label=Beacon Voice,widget=toggle,min=0,max=1"`
	Language       int    `ini:"language"       sparq:"advanced,label=Language,widget=number"`
	ActiveHangTime int    `ini:"activeHangTime" sparq:"advanced,label=Active Hang Time,unit=s"`
	Logging        int    `ini:"logging"        sparq:"advanced,label=Logging,widget=toggle,min=0,max=1"`
}

func (DStarRepeater) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "dstarrepeater",
		Label:   "D-Star Repeater",
		INIPath: "/etc/dstarrepeater",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "Callsign", Label: "Callsign", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "callsign", Section: "", Label: "Callsign", Type: TypeString, Widget: WidgetText, Shared: "callsign", Simple: true, Required: true},
				{Name: "gateway", INIKey: "gateway", Section: "", Label: "Gateway", Type: TypeString, Widget: WidgetText, Shared: "callsign", Simple: true},
				{Name: "mode", INIKey: "mode", Section: "", Label: "Mode", Type: TypeInt, Widget: WidgetNumber},
				{Name: "ack", INIKey: "ack", Section: "", Label: "Ack", Type: TypeInt, Widget: WidgetNumber},
				{Name: "restriction", INIKey: "restriction", Section: "", Label: "Restriction", Type: TypeBool, Widget: WidgetToggle},
				{Name: "rpt1_validation", INIKey: "rpt1Validation", Section: "", Label: "RPT1 Validation", Type: TypeBool, Widget: WidgetToggle},
				{Name: "dtmf_blanking", INIKey: "dtmfBlanking", Section: "", Label: "DTMF Blanking", Type: TypeBool, Widget: WidgetToggle},
				{Name: "error_reply", INIKey: "errorReply", Section: "", Label: "Error Reply", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Network", Label: "Network", Fields: []FieldDescriptor{
				{Name: "gateway_address", INIKey: "gatewayAddress", Section: "", Label: "Gateway Address", Type: TypeString, Widget: WidgetHost},
				{Name: "gateway_port", INIKey: "gatewayPort", Section: "", Label: "Gateway Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "local_address", INIKey: "localAddress", Section: "", Label: "Local Address", Type: TypeString, Widget: WidgetHost},
				{Name: "local_port", INIKey: "localPort", Section: "", Label: "Local Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "network_name", INIKey: "networkName", Section: "", Label: "Network Name", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "Modem", Label: "Modem", Fields: []FieldDescriptor{
				{Name: "modem_type", INIKey: "modemType", Section: "", Label: "Modem Type", Type: TypeEnum, Widget: WidgetSelect, Enum: []string{"MMDVM", "DVAP", "DVRPTR", "DVMEGA"}, Simple: true},
				{Name: "mmdvm_port", INIKey: "mmdvmPort", Section: "", Label: "MMDVM Port", Type: TypeString, Widget: WidgetPath, Shared: "modem_port", Simple: true},
			}},
			{Name: "Controller", Label: "Controller", Fields: []FieldDescriptor{
				{Name: "controller_type", INIKey: "controllerType", Section: "", Label: "Controller Type", Type: TypeString, Widget: WidgetText},
				{Name: "serial_config", INIKey: "serialConfig", Section: "", Label: "Serial Config", Type: TypeInt, Widget: WidgetNumber},
				{Name: "ptt_invert", INIKey: "pttInvert", Section: "", Label: "PTT Invert", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Timing", Label: "Timing", Fields: []FieldDescriptor{
				{Name: "timeout", INIKey: "timeout", Section: "", Label: "Timeout", Type: TypeInt, Widget: WidgetNumber, Unit: "s"},
				{Name: "ack_time", INIKey: "ackTime", Section: "", Label: "Ack Time", Type: TypeInt, Widget: WidgetNumber, Unit: "ms"},
				{Name: "beacon_time", INIKey: "beaconTime", Section: "", Label: "Beacon Time", Type: TypeInt, Widget: WidgetNumber, Unit: "s"},
				{Name: "beacon_text", INIKey: "beaconText", Section: "", Label: "Beacon Text", Type: TypeString, Widget: WidgetText},
				{Name: "beacon_voice", INIKey: "beaconVoice", Section: "", Label: "Beacon Voice", Type: TypeBool, Widget: WidgetToggle},
				{Name: "language", INIKey: "language", Section: "", Label: "Language", Type: TypeInt, Widget: WidgetNumber},
				{Name: "active_hang_time", INIKey: "activeHangTime", Section: "", Label: "Active Hang Time", Type: TypeInt, Widget: WidgetNumber, Unit: "s"},
				{Name: "logging", INIKey: "logging", Section: "", Label: "Logging", Type: TypeBool, Widget: WidgetToggle},
			}},
		},
	}
}

func init() { Register(DStarRepeater{}) }
