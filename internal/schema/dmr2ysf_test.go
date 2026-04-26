package schema

import "testing"

func TestDMR2YSFDescriptor(t *testing.T) {
	d := DMR2YSF{}
	desc := d.Descriptor()
	if desc.Name != "dmr2ysf" {
		t.Errorf("Name = %q", desc.Name)
	}
	if desc.INIPath != "/etc/dmr2ysf" {
		t.Errorf("INIPath = %q", desc.INIPath)
	}
	expectSections(t, d, "YSF Network", "DMR Network", "DMR Id Lookup", "Log", "Enabled")
}

func TestDMR2YSFRoundTrip(t *testing.T) {
	roundTripFixture(t, "../../test/fixtures/daemon-inis/dmr2ysf.good")
	tags := iniTagsForStruct(DMR2YSF{})
	for _, need := range []string{"DMR Network.Id", "YSF Network.Callsign", "Enabled.Enabled"} {
		if !tags[need] {
			t.Errorf("DMR2YSF missing %s ini tag", need)
		}
	}
}
