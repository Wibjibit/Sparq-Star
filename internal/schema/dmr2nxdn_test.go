package schema

import "testing"

func TestDMR2NXDNDescriptor(t *testing.T) {
	d := DMR2NXDN{}
	desc := d.Descriptor()
	if desc.Name != "dmr2nxdn" {
		t.Errorf("Name = %q", desc.Name)
	}
	if desc.INIPath != "/etc/dmr2nxdn" {
		t.Errorf("INIPath = %q", desc.INIPath)
	}
	expectSections(t, d, "NXDN Network", "DMR Network", "DMR Id Lookup", "NXDN Id Lookup", "Log", "Enabled")
}

func TestDMR2NXDNRoundTrip(t *testing.T) {
	roundTripFixture(t, "../../test/fixtures/daemon-inis/dmr2nxdn.good")
	tags := iniTagsForStruct(DMR2NXDN{})
	for _, need := range []string{"DMR Network.Id", "DMR Network.Password", "Enabled.Enabled"} {
		if !tags[need] {
			t.Errorf("DMR2NXDN missing %s ini tag", need)
		}
	}
}

// Bridge daemons must expose the Enabled toggle as simple=true so users can
// flip them on with one click without ever opening the Advanced tab.
func TestBridgeDaemonsEnabledIsSimple(t *testing.T) {
	bridges := []Daemon{YSF2DMR{}, DMR2YSF{}, YSF2NXDN{}, YSF2P25{}, DMR2NXDN{}}
	for _, d := range bridges {
		name := d.Descriptor().Name
		var found, simple bool
		for _, s := range d.Descriptor().Sections {
			if s.Name != "Enabled" {
				continue
			}
			for _, f := range s.Fields {
				if f.INIKey == "Enabled" {
					found = true
					simple = f.Simple
				}
			}
		}
		if !found {
			t.Errorf("%s: no [Enabled].Enabled field", name)
			continue
		}
		if !simple {
			t.Errorf("%s: [Enabled].Enabled must be simple=true", name)
		}
	}
}
