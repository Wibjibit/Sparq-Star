package schema

import "testing"

func TestYSF2NXDNDescriptor(t *testing.T) {
	d := YSF2NXDN{}
	desc := d.Descriptor()
	if desc.Name != "ysf2nxdn" {
		t.Errorf("Name = %q", desc.Name)
	}
	if desc.INIPath != "/etc/ysf2nxdn" {
		t.Errorf("INIPath = %q", desc.INIPath)
	}
	expectSections(t, d, "Info", "YSF Network", "NXDN Network", "NXDN Id Lookup", "Log", "aprs.fi", "Enabled")
}

func TestYSF2NXDNRoundTrip(t *testing.T) {
	roundTripFixture(t, "../../test/fixtures/daemon-inis/ysf2nxdn.good")
	tags := iniTagsForStruct(YSF2NXDN{})
	for _, need := range []string{"NXDN Network.Id", "NXDN Network.RAN", "Enabled.Enabled"} {
		if !tags[need] {
			t.Errorf("YSF2NXDN missing %s ini tag", need)
		}
	}
}
