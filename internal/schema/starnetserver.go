package schema

// StarNetServer is a flat key=value file; Descriptor groups into virtual
// sections (General, ircddb, StarNet1..5).
type StarNetServer struct {
	Callsign string `ini:"callsign" sparq:"simple,label=Callsign,shared=callsign,required=true"`
	Address  string `ini:"address"  sparq:"advanced,label=Address,widget=host"`

	IrcddbHostname string `ini:"ircddbHostname" sparq:"advanced,label=ircDDB Hostname,widget=host"`
	IrcddbPort     int    `ini:"ircddbPort"     sparq:"advanced,label=ircDDB Port,widget=port,min=1,max=65535"`
	IrcddbUsername string `ini:"ircddbUsername" sparq:"advanced,label=ircDDB Username"`
	IrcddbPassword string `ini:"ircddbPassword" sparq:"advanced,label=ircDDB Password,widget=secret,secret=true"`

	StarNetBand1           string `ini:"starNetBand1"              sparq:"advanced,label=StarNet 1 Band"`
	StarNetCallsign1       string `ini:"starNetCallsign1"          sparq:"simple,label=StarNet 1 Callsign"`
	StarNetLogoff1         string `ini:"starNetLogoff1"            sparq:"advanced,label=StarNet 1 Logoff"`
	StarNetInfo1           string `ini:"starNetInfo1"              sparq:"advanced,label=StarNet 1 Info"`
	StarNetPermanent1      string `ini:"starNetPermanent1"         sparq:"advanced,label=StarNet 1 Permanent"`
	StarNetUserTimeout1    int    `ini:"starNetUserTimeout1"       sparq:"advanced,label=StarNet 1 User Timeout,unit=s"`
	StarNetGroupTimeout1   int    `ini:"starNetGroupTimeout1"      sparq:"advanced,label=StarNet 1 Group Timeout,unit=s"`
	StarNetCallsignSwitch1 int    `ini:"starNetCallsignSwitch1"    sparq:"advanced,label=StarNet 1 Callsign Switch,widget=toggle,min=0,max=1"`
	StarNetTXMsgSwitch1    int    `ini:"starNetTXMsgSwitch1"       sparq:"advanced,label=StarNet 1 TX Msg Switch,widget=toggle,min=0,max=1"`
	StarNetReflector1      string `ini:"starNetReflector1"         sparq:"advanced,label=StarNet 1 Reflector"`

	LogEnabled     int    `ini:"logEnabled"     sparq:"advanced,label=Log Enabled,widget=toggle,min=0,max=1"`
	RemoteEnabled  int    `ini:"remoteEnabled"  sparq:"advanced,label=Remote Enabled,widget=toggle,min=0,max=1"`
	RemotePassword string `ini:"remotePassword" sparq:"advanced,label=Remote Password,widget=secret,secret=true"`
	RemotePort     int    `ini:"remotePort"     sparq:"advanced,label=Remote Port,widget=port,min=1,max=65535"`
}

func (StarNetServer) Descriptor() DaemonDescriptor {
	starnetGroup := func(n int) SectionDescriptor {
		suffix := func(k string) string { return k }
		_ = suffix
		idx := ""
		switch n {
		case 1:
			idx = "1"
		case 2:
			idx = "2"
		case 3:
			idx = "3"
		case 4:
			idx = "4"
		case 5:
			idx = "5"
		}
		return SectionDescriptor{
			Name:  "StarNet" + idx,
			Label: "StarNet " + idx,
			Fields: []FieldDescriptor{
				{Name: "starnet_band" + idx, INIKey: "starNetBand" + idx, Section: "", Label: "Band", Type: TypeString, Widget: WidgetText},
				{Name: "starnet_callsign" + idx, INIKey: "starNetCallsign" + idx, Section: "", Label: "Callsign", Type: TypeString, Widget: WidgetText},
				{Name: "starnet_logoff" + idx, INIKey: "starNetLogoff" + idx, Section: "", Label: "Logoff", Type: TypeString, Widget: WidgetText},
				{Name: "starnet_info" + idx, INIKey: "starNetInfo" + idx, Section: "", Label: "Info", Type: TypeString, Widget: WidgetText},
				{Name: "starnet_permanent" + idx, INIKey: "starNetPermanent" + idx, Section: "", Label: "Permanent", Type: TypeString, Widget: WidgetText},
				{Name: "starnet_user_timeout" + idx, INIKey: "starNetUserTimeout" + idx, Section: "", Label: "User Timeout", Type: TypeInt, Widget: WidgetNumber, Unit: "s"},
				{Name: "starnet_group_timeout" + idx, INIKey: "starNetGroupTimeout" + idx, Section: "", Label: "Group Timeout", Type: TypeInt, Widget: WidgetNumber, Unit: "s"},
				{Name: "starnet_callsign_switch" + idx, INIKey: "starNetCallsignSwitch" + idx, Section: "", Label: "Callsign Switch", Type: TypeBool, Widget: WidgetToggle},
				{Name: "starnet_tx_msg_switch" + idx, INIKey: "starNetTXMsgSwitch" + idx, Section: "", Label: "TX Msg Switch", Type: TypeBool, Widget: WidgetToggle},
				{Name: "starnet_reflector" + idx, INIKey: "starNetReflector" + idx, Section: "", Label: "Reflector", Type: TypeString, Widget: WidgetText},
			},
		}
	}

	return DaemonDescriptor{
		Name:    "starnetserver",
		Label:   "StarNetServer",
		INIPath: "/etc/starnetserver",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "callsign", Section: "", Label: "Callsign", Type: TypeString, Widget: WidgetText, Shared: "callsign", Simple: true, Required: true},
				{Name: "address", INIKey: "address", Section: "", Label: "Address", Type: TypeString, Widget: WidgetHost},
				{Name: "log_enabled", INIKey: "logEnabled", Section: "", Label: "Log Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "remote_enabled", INIKey: "remoteEnabled", Section: "", Label: "Remote Enabled", Type: TypeBool, Widget: WidgetToggle},
				{Name: "remote_password", INIKey: "remotePassword", Section: "", Label: "Remote Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
				{Name: "remote_port", INIKey: "remotePort", Section: "", Label: "Remote Port", Type: TypeInt, Widget: WidgetPort},
			}},
			{Name: "ircddb", Label: "ircDDB", Fields: []FieldDescriptor{
				{Name: "ircddb_hostname", INIKey: "ircddbHostname", Section: "", Label: "ircDDB Hostname", Type: TypeString, Widget: WidgetHost},
				{Name: "ircddb_port", INIKey: "ircddbPort", Section: "", Label: "ircDDB Port", Type: TypeInt, Widget: WidgetPort},
				{Name: "ircddb_username", INIKey: "ircddbUsername", Section: "", Label: "ircDDB Username", Type: TypeString, Widget: WidgetText},
				{Name: "ircddb_password", INIKey: "ircddbPassword", Section: "", Label: "ircDDB Password", Type: TypeString, Widget: WidgetSecret, Secret: true},
			}},
			starnetGroup(1),
			starnetGroup(2),
			starnetGroup(3),
			starnetGroup(4),
			starnetGroup(5),
		},
	}
}

func init() { Register(StarNetServer{}) }
