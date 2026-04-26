package schema

import "testing"

func TestPiStarRemoteDescriptor(t *testing.T) {
	d := PiStarRemote{}.Descriptor()
	if d.Name != "pistar-remote" {
		t.Errorf("Name = %q", d.Name)
	}
	if d.INIPath != "/etc/pistar-remote" {
		t.Errorf("INIPath = %q", d.INIPath)
	}
	if d.Restart != RestartNone {
		t.Errorf("Restart = %q, want none", d.Restart)
	}
	// The enable.enabled field carries literal true/false strings, not 0/1.
	var found bool
	for _, sec := range d.Sections {
		if sec.Name != "enable" {
			continue
		}
		for _, f := range sec.Fields {
			if f.INIKey == "enabled" {
				found = true
				if f.Type != TypeEnum {
					t.Errorf("enabled Type=%v, want enum", f.Type)
				}
				if len(f.Enum) != 2 || f.Enum[0] != "true" || f.Enum[1] != "false" {
					t.Errorf("enabled Enum=%v, want [true false]", f.Enum)
				}
			}
		}
	}
	if !found {
		t.Error("enable.enabled field not found")
	}
	if _, ok := Get("pistar-remote"); !ok {
		t.Fatal("not registered")
	}
}
