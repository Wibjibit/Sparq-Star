package schema

// IRCDDBGateway is a flat key=value file (no [Section] headers). The `ini`
// tags carry bare key names; Descriptor() groups them into virtual sections
// for the form renderer. The parseini codec stores flat keys under section
// "" — the helper and form layer translate Section="" <-> flat.
type IRCDDBGateway struct {
	GatewayType     int     `ini:"gatewayType"     sparq:"advanced,label=Gateway Type,widget=select,enum=Repeater|Hotspot"`
	GatewayCallsign string  `ini:"gatewayCallsign" sparq:"simple,label=Gateway Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$,required=true"`
	GatewayAddress  string  `ini:"gatewayAddress"  sparq:"advanced,label=Gateway Address,widget=host"`
	IcomAddress     string  `ini:"icomAddress"     sparq:"advanced,label=Icom Address,widget=host"`
	IcomPort        int     `ini:"icomPort"        sparq:"advanced,label=Icom Port,widget=port,min=1,max=65535"`
	HbAddress       string  `ini:"hbAddress"       sparq:"advanced,label=HB Address,widget=host"`
	HbPort          int     `ini:"hbPort"          sparq:"advanced,label=HB Port,widget=port,min=1,max=65535"`
	Latitude        float64 `ini:"latitude"        sparq:"advanced,label=Latitude"`
	Longitude       float64 `ini:"longitude"       sparq:"advanced,label=Longitude"`
	Description1    string  `ini:"description1"    sparq:"advanced,label=Description 1"`
	Description2    string  `ini:"description2"    sparq:"advanced,label=Description 2"`
	URL             string  `ini:"url"             sparq:"advanced,label=URL,widget=url"`

	RepeaterCall1    string  `ini:"repeaterCall1"    sparq:"simple,label=Repeater 1 Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$"`
	RepeaterBand1    string  `ini:"repeaterBand1"    sparq:"advanced,label=Repeater 1 Band"`
	RepeaterAddress1 string  `ini:"repeaterAddress1" sparq:"advanced,label=Repeater 1 Address,widget=host"`
	RepeaterPort1    int     `ini:"repeaterPort1"    sparq:"advanced,label=Repeater 1 Port,widget=port,min=1,max=65535"`
	Reflector1       string  `ini:"reflector1"       sparq:"simple,label=Startup Reflector 1"`
	AtStartup1       int     `ini:"atStartup1"       sparq:"advanced,label=Connect at Startup 1,widget=toggle,min=0,max=1"`
	Frequency1       float64 `ini:"frequency1"       sparq:"advanced,label=Frequency 1,unit=MHz"`

	IrcddbEnabled  int    `ini:"ircddbEnabled"  sparq:"advanced,label=ircDDB Enabled,widget=toggle,min=0,max=1"`
	IrcddbHostname string `ini:"ircddbHostname" sparq:"advanced,label=ircDDB Hostname,widget=host"`
	IrcddbUsername string `ini:"ircddbUsername" sparq:"advanced,label=ircDDB Username"`
	IrcddbPassword string `ini:"ircddbPassword" sparq:"advanced,label=ircDDB Password,widget=secret,secret=true"`

	APRSEnabled int    `ini:"aprsEnabled" sparq:"advanced,label=APRS Enabled,widget=toggle,min=0,max=1"`
	APRSAddress string `ini:"aprsAddress" sparq:"advanced,label=APRS Address,widget=host"`
	APRSPort    int    `ini:"aprsPort"    sparq:"advanced,label=APRS Port,widget=port,min=1,max=65535"`

	DextraEnabled int `ini:"dextraEnabled" sparq:"advanced,label=DExtra Enabled,widget=toggle,min=0,max=1"`
	DPlusEnabled  int `ini:"dplusEnabled"  sparq:"advanced,label=DPlus Enabled,widget=toggle,min=0,max=1"`
	DCSEnabled    int `ini:"dcsEnabled"    sparq:"advanced,label=DCS Enabled,widget=toggle,min=0,max=1"`
	CCSEnabled    int `ini:"ccsEnabled"    sparq:"advanced,label=CCS Enabled,widget=toggle,min=0,max=1"`
	XLXEnabled    int `ini:"xlxEnabled"    sparq:"advanced,label=XLX Enabled,widget=toggle,min=0,max=1"`

	RemoteEnabled  int    `ini:"remoteEnabled"  sparq:"advanced,label=Remote Enabled,widget=toggle,min=0,max=1"`
	RemotePassword string `ini:"remotePassword" sparq:"advanced,label=Remote Password,widget=secret,secret=true"`
	RemotePort     int    `ini:"remotePort"     sparq:"advanced,label=Remote Port,widget=port,min=1,max=65535"`
	Language       int    `ini:"language"       sparq:"advanced,label=Language,widget=number"`
	LogEnabled     int    `ini:"logEnabled"     sparq:"advanced,label=Log Enabled,widget=toggle,min=0,max=1"`
}

// Descriptor groups a flat file's keys into virtual sections. The Section
// name on each FieldDescriptor is still "" because parseini stores flat keys
// under that; only the UI uses the Label grouping.
func (IRCDDBGateway) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "ircddbgateway",
		Label:   "ircDDBGateway",
		INIPath: "/etc/ircddbgateway",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "Gateway", Label: "Gateway", Fields: []FieldDescriptor{
				{Name: "gateway_type", INIKey: "gatewayType", Section: "", Label: "Gateway Type", Type: TypeInt, Widget: WidgetSelect},
				{Name: "gateway_callsign", INIKey: "gatewayCallsign", Section: "", Label: "Gateway Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign", Simple: true, Required: true},
				{Name: "gateway_address", INIKey: "gatewayAddress", Section: "", Label: "Gateway Address", Type: TypeString, Widget: WidgetHost},
				{Name: "icom_address", INIKey: "icomAddress", Section: "", Label: "Icom Address", Type: TypeString, Widget: WidgetHost},
				{Name: "icom_port", INIKey: "icomPort", Section: "", Label: "Icom Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "hb_address", INIKey: "hbAddress", Section: "", Label: "HB Address", Type: TypeString, Widget: WidgetHost},
				{Name: "hb_port", INIKey: "hbPort", Section: "", Label: "HB Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "latitude", INIKey: "latitude", Section: "", Label: "Latitude", Type: TypeFloat, Widget: WidgetText},
				{Name: "longitude", INIKey: "longitude", Section: "", Label: "Longitude", Type: TypeFloat, Widget: WidgetText},
				{Name: "description1", INIKey: "description1", Section: "", Label: "Description 1", Type: TypeString, Widget: WidgetText},
				{Name: "description2", INIKey: "description2", Section: "", Label: "Description 2", Type: TypeString, Widget: WidgetText},
				{Name: "url", INIKey: "url", Section: "", Label: "URL", Type: TypeString, Widget: WidgetURL},
			}},
			{Name: "Repeater1", Label: "Repeater 1", Fields: []FieldDescriptor{
				{Name: "repeater_call1", INIKey: "repeaterCall1", Section: "", Label: "Repeater 1 Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign", Simple: true},
				{Name: "repeater_band1", INIKey: "repeaterBand1", Section: "", Label: "Repeater 1 Band", Type: TypeString, Widget: WidgetText},
				{Name: "repeater_address1", INIKey: "repeaterAddress1", Section: "", Label: "Repeater 1 Address", Type: TypeString, Widget: WidgetHost},
				{Name: "repeater_port1", INIKey: "repeaterPort1", Section: "", Label: "Repeater 1 Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "reflector1", INIKey: "reflector1", Section: "", Label: "Startup Reflector 1", Type: TypeString, Widget: WidgetText, Simple: true},
				{Name: "at_startup1", INIKey: "atStartup1", Section: "", Label: "Connect at Startup 1", Type: TypeBool, Widget: WidgetToggle},
				{Name: "frequency1", INIKey: "frequency1", Section: "", Label: "Frequency 1", Type: TypeFloat, Widget: WidgetFrequency, Unit: "MHz"},
			}},
			{Name: "Network", Label: "Network", Fields: []FieldDescriptor{
				{Name: "ircddb_enabled", INIKey: "ircddbEnabled", Section: "", Label: "ircDDB Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "ircddb_hostname", INIKey: "ircddbHostname", Section: "", Label: "ircDDB Hostname", Type: TypeString, Widget: WidgetHost},
				{Name: "ircddb_username", INIKey: "ircddbUsername", Section: "", Label: "ircDDB Username", Type: TypeString, Widget: WidgetText},
				{Name: "ircddb_password", INIKey: "ircddbPassword", Section: "", Label: "ircDDB Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
			}},
			{Name: "APRS", Label: "APRS", Fields: []FieldDescriptor{
				{Name: "aprs_enabled", INIKey: "aprsEnabled", Section: "", Label: "APRS Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "aprs_address", INIKey: "aprsAddress", Section: "", Label: "APRS Address", Type: TypeString, Widget: WidgetHost},
				{Name: "aprs_port", INIKey: "aprsPort", Section: "", Label: "APRS Port", Type: TypeInt, Widget: WidgetPort},
			}},
			{Name: "Protocols", Label: "Protocols", Fields: []FieldDescriptor{
				{Name: "dextra_enabled", INIKey: "dextraEnabled", Section: "", Label: "DExtra Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "dplus_enabled", INIKey: "dplusEnabled", Section: "", Label: "DPlus Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "dcs_enabled", INIKey: "dcsEnabled", Section: "", Label: "DCS Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "ccs_enabled", INIKey: "ccsEnabled", Section: "", Label: "CCS Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "xlx_enabled", INIKey: "xlxEnabled", Section: "", Label: "XLX Enabled", Type: TypeBool, Widget: WidgetToggle},
			}},
			{Name: "Remote", Label: "Remote", Fields: []FieldDescriptor{
				{Name: "remote_enabled", INIKey: "remoteEnabled", Section: "", Label: "Remote Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "remote_password", INIKey: "remotePassword", Section: "", Label: "Remote Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
				{Name: "remote_port", INIKey: "remotePort", Section: "", Label: "Remote Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "language", INIKey: "language", Section: "", Label: "Language", Type: TypeInt, Widget: WidgetNumber},
				{Name: "log_enabled", INIKey: "logEnabled", Section: "", Label: "Log Enabled", Type: TypeBool, Widget: WidgetToggle},
			}},
		},
	}
}

func init() { Register(IRCDDBGateway{}) }
