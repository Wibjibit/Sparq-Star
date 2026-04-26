package schema

import "testing"

func TestM17GatewayDescriptor(t *testing.T) {
	d := M17Gateway{}
	desc := d.Descriptor()
	if desc.Name != "m17gateway" {
		t.Errorf("Name = %q, want m17gateway", desc.Name)
	}
	if desc.INIPath != "/etc/m17gateway" {
		t.Errorf("INIPath = %q", desc.INIPath)
	}
	if desc.Restart != RestartDaemon {
		t.Errorf("Restart = %q", desc.Restart)
	}
	expectSections(t, d, "General", "Info", "Log", "Voice", "APRS", "Network", "Remote Commands")
}

func TestM17GatewayRoundTrip(t *testing.T) {
	roundTripFixture(t, "../../test/fixtures/daemon-inis/m17gateway.good")
	tags := iniTagsForStruct(M17Gateway{})
	for _, need := range []string{"General.Callsign", "Info.RXFrequency", "Network.Startup"} {
		if !tags[need] {
			t.Errorf("M17Gateway missing %s ini tag", need)
		}
	}
}
