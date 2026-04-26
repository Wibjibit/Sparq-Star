package schema

import "testing"

func TestYSF2DMRDescriptor(t *testing.T) {
	d := YSF2DMR{}
	desc := d.Descriptor()
	if desc.Name != "ysf2dmr" {
		t.Errorf("Name = %q", desc.Name)
	}
	if desc.INIPath != "/etc/ysf2dmr" {
		t.Errorf("INIPath = %q", desc.INIPath)
	}
	expectSections(t, d, "Info", "YSF Network", "DMR Network", "DMR Id Lookup", "Log", "aprs.fi", "Enabled")
}

func TestYSF2DMRRoundTrip(t *testing.T) {
	roundTripFixture(t, "../../test/fixtures/daemon-inis/ysf2dmr.good")
	tags := iniTagsForStruct(YSF2DMR{})
	for _, need := range []string{"DMR Network.Id", "DMR Network.Password", "aprs.fi.APIKey", "Enabled.Enabled"} {
		if !tags[need] {
			t.Errorf("YSF2DMR missing %s ini tag", need)
		}
	}
}
