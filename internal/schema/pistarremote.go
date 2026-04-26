package schema

// PiStarRemote has real [Section] headers, but the [enable] section uses
// literal "true"/"false" strings for the `enabled` key instead of the 0/1
// convention used elsewhere. The form renderer must translate accordingly
// (see field comment below). Restart is RestartNone because this is a
// userland script consulted on-demand, not a long-running daemon.
type PiStarRemote struct {
	// Enabled uses literal "true"/"false" string values — not 0/1. The form
	// layer must present a toggle and write "true"|"false" on save.
	Enabled string `ini:"enable.enabled" sparq:"simple,label=Enabled,widget=toggle,enum=true|false"`

	KeeperCallsign string `ini:"keeper.callsign" sparq:"simple,label=Keeper Callsign,shared=callsign,pattern=^[A-Z0-9/-]{3,10}$,required=true"`

	DStarSvcKill    string `ini:"d-star.svckill"    sparq:"advanced,label=D-Star Service Kill UR"`
	DStarSvcRestart string `ini:"d-star.svcrestart" sparq:"advanced,label=D-Star Service Restart UR"`
	DStarReboot     string `ini:"d-star.reboot"     sparq:"advanced,label=D-Star Reboot UR"`

	DMRSvcKill    string `ini:"dmr.svckill"    sparq:"advanced,label=DMR Service Kill TG"`
	DMRSvcRestart string `ini:"dmr.svcrestart" sparq:"advanced,label=DMR Service Restart TG"`
	DMRReboot     string `ini:"dmr.reboot"     sparq:"advanced,label=DMR Reboot TG"`

	YSFSvcKill    string `ini:"ysf.svckill"    sparq:"advanced,label=YSF Service Kill Room"`
	YSFSvcRestart string `ini:"ysf.svcrestart" sparq:"advanced,label=YSF Service Restart Room"`
	YSFReboot     string `ini:"ysf.reboot"     sparq:"advanced,label=YSF Reboot Room"`

	P25SvcKill    string `ini:"p25.svckill"    sparq:"advanced,label=P25 Service Kill TG,pattern=^[0-9]{1,5}$"`
	P25SvcRestart string `ini:"p25.svcrestart" sparq:"advanced,label=P25 Service Restart TG,pattern=^[0-9]{1,5}$"`
	P25Reboot     string `ini:"p25.reboot"     sparq:"advanced,label=P25 Reboot TG,pattern=^[0-9]{1,5}$"`

	M17SvcKill    string `ini:"m17.svckill"    sparq:"advanced,label=M17 Service Kill Dest"`
	M17SvcRestart string `ini:"m17.svcrestart" sparq:"advanced,label=M17 Service Restart Dest"`
	M17Reboot     string `ini:"m17.reboot"     sparq:"advanced,label=M17 Reboot Dest"`
}

func (PiStarRemote) Descriptor() DaemonDescriptor {
	return DaemonDescriptor{
		Name:    "pistar-remote",
		Label:   "Pi-Star Remote",
		INIPath: "/etc/pistar-remote",
		Restart: RestartNone,
		Sections: []SectionDescriptor{
			{Name: "enable", Label: "Enable", Fields: []FieldDescriptor{
				// Value is literal "true"/"false" string, not 0/1.
				{Name: "enabled", INIKey: "enabled", Section: "enable", Label: "Enabled", Type: TypeEnum, Widget: WidgetToggle, Enum: []string{"true", "false"}, Simple: true},
			}},
			{Name: "keeper", Label: "Keeper", Fields: []FieldDescriptor{
				{Name: "keeper_callsign", INIKey: "callsign", Section: "keeper", Label: "Keeper Callsign", Type: TypeString, Widget: WidgetText, Pattern: "^[A-Z0-9/-]{3,10}$", Shared: "callsign", Simple: true, Required: true},
			}},
			{Name: "d-star", Label: "D-Star Commands", Fields: []FieldDescriptor{
				{Name: "dstar_svckill", INIKey: "svckill", Section: "d-star", Label: "Service Kill UR", Type: TypeString, Widget: WidgetText},
				{Name: "dstar_svcrestart", INIKey: "svcrestart", Section: "d-star", Label: "Service Restart UR", Type: TypeString, Widget: WidgetText},
				{Name: "dstar_reboot", INIKey: "reboot", Section: "d-star", Label: "Reboot UR", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "dmr", Label: "DMR Commands", Fields: []FieldDescriptor{
				{Name: "dmr_svckill", INIKey: "svckill", Section: "dmr", Label: "Service Kill TG", Type: TypeString, Widget: WidgetText},
				{Name: "dmr_svcrestart", INIKey: "svcrestart", Section: "dmr", Label: "Service Restart TG", Type: TypeString, Widget: WidgetText},
				{Name: "dmr_reboot", INIKey: "reboot", Section: "dmr", Label: "Reboot TG", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "ysf", Label: "YSF Commands", Fields: []FieldDescriptor{
				{Name: "ysf_svckill", INIKey: "svckill", Section: "ysf", Label: "Service Kill Room", Type: TypeString, Widget: WidgetText},
				{Name: "ysf_svcrestart", INIKey: "svcrestart", Section: "ysf", Label: "Service Restart Room", Type: TypeString, Widget: WidgetText},
				{Name: "ysf_reboot", INIKey: "reboot", Section: "ysf", Label: "Reboot Room", Type: TypeString, Widget: WidgetText},
			}},
			{Name: "p25", Label: "P25 Commands", Fields: []FieldDescriptor{
				{Name: "p25_svckill", INIKey: "svckill", Section: "p25", Label: "Service Kill TG", Type: TypeString, Widget: WidgetText, Pattern: "^[0-9]{1,5}$"},
				{Name: "p25_svcrestart", INIKey: "svcrestart", Section: "p25", Label: "Service Restart TG", Type: TypeString, Widget: WidgetText, Pattern: "^[0-9]{1,5}$"},
				{Name: "p25_reboot", INIKey: "reboot", Section: "p25", Label: "Reboot TG", Type: TypeString, Widget: WidgetText, Pattern: "^[0-9]{1,5}$"},
			}},
			{Name: "m17", Label: "M17 Commands", Fields: []FieldDescriptor{
				{Name: "m17_svckill", INIKey: "svckill", Section: "m17", Label: "Service Kill Dest", Type: TypeString, Widget: WidgetText},
				{Name: "m17_svcrestart", INIKey: "svcrestart", Section: "m17", Label: "Service Restart Dest", Type: TypeString, Widget: WidgetText},
				{Name: "m17_reboot", INIKey: "reboot", Section: "m17", Label: "Reboot Dest", Type: TypeString, Widget: WidgetText},
			}},
		},
	}
}

func init() { Register(PiStarRemote{}) }
