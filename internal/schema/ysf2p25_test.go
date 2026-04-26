package schema

import "testing"

func TestYSF2P25Descriptor(t *testing.T) {
	d := YSF2P25{}
	desc := d.Descriptor()
	if desc.Name != "ysf2p25" {
		t.Errorf("Name = %q", desc.Name)
	}
	if desc.INIPath != "/etc/ysf2p25" {
		t.Errorf("INIPath = %q", desc.INIPath)
	}
	expectSections(t, d, "Info", "YSF Network", "P25 Network", "DMR Id Lookup", "Log", "Enabled")
}

func TestYSF2P25RoundTrip(t *testing.T) {
	roundTripFixture(t, "../../test/fixtures/daemon-inis/ysf2p25.good")
	tags := iniTagsForStruct(YSF2P25{})
	for _, need := range []string{"P25 Network.Id", "P25 Network.NAC", "Enabled.Enabled"} {
		if !tags[need] {
			t.Errorf("YSF2P25 missing %s ini tag", need)
		}
	}
}
