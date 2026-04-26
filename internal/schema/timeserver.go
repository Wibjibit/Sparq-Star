package schema

// TimeServer is a flat key=value file. Single virtual "General" section.
type TimeServer struct {
	Callsign string `ini:"callsign" sparq:"simple,label=Callsign,shared=callsign,required=true"`
	SendA    int    `ini:"sendA"    sparq:"advanced,label=Send Module A,widget=toggle,min=0,max=1"`
	SendB    int    `ini:"sendB"    sparq:"advanced,label=Send Module B,widget=toggle,min=0,max=1"`
	SendC    int    `ini:"sendC"    sparq:"advanced,label=Send Module C,widget=toggle,min=0,max=1"`
	SendD    int    `ini:"sendD"    sparq:"advanced,label=Send Module D,widget=toggle,min=0,max=1"`
	SendE    int    `ini:"sendE"    sparq:"advanced,label=Send Module E,widget=toggle,min=0,max=1"`
	Address  string `ini:"address"  sparq:"advanced,label=Address,widget=host"`
	Language int    `ini:"language" sparq:"advanced,label=Language,widget=number"`
	Format   int    `ini:"format"   sparq:"advanced,label=Format,widget=number"`
	Interval int    `ini:"interval" sparq:"simple,label=Interval,unit=min"`
}

func (TimeServer) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "timeserver",
		Label:   "TimeServer",
		INIPath: "/etc/timeserver",
		Restart: RestartDaemon,
		Sections: []SectionDescriptor{
			{Name: "General", Label: "General", Fields: []FieldDescriptor{
				{Name: "callsign", INIKey: "callsign", Section: "", Label: "Callsign", Type: TypeString, Widget: WidgetText, Shared: "callsign", Simple: true, Required: true},
				{Name: "send_a", INIKey: "sendA", Section: "", Label: "Send Module A", Type: TypeBool, Widget: WidgetToggle},
				{Name: "send_b", INIKey: "sendB", Section: "", Label: "Send Module B", Type: TypeBool, Widget: WidgetToggle},
				{Name: "send_c", INIKey: "sendC", Section: "", Label: "Send Module C", Type: TypeBool, Widget: WidgetToggle},
				{Name: "send_d", INIKey: "sendD", Section: "", Label: "Send Module D", Type: TypeBool, Widget: WidgetToggle},
				{Name: "send_e", INIKey: "sendE", Section: "", Label: "Send Module E", Type: TypeBool, Widget: WidgetToggle},
				{Name: "address", INIKey: "address", Section: "", Label: "Address", Type: TypeString, Widget: WidgetHost},
				{Name: "language", INIKey: "language", Section: "", Label: "Language", Type: TypeInt, Widget: WidgetNumber},
				{Name: "format", INIKey: "format", Section: "", Label: "Format", Type: TypeInt, Widget: WidgetNumber},
				{Name: "interval", INIKey: "interval", Section: "", Label: "Interval", Type: TypeInt, Widget: WidgetNumber, Unit: "min", Simple: true},
			}},
		},
	}
}

func init() { Register(TimeServer{}) }
