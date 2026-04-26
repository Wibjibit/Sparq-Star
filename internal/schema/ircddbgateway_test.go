package schema

import "testing"

func TestIRCDDBGatewayDescriptor(t *testing.T) {
	d := IRCDDBGateway{}.Descriptor()
	if d.Name != "ircddbgateway" {
		t.Errorf("Name = %q", d.Name)
	}
	if d.INIPath != "/etc/ircddbgateway" {
		t.Errorf("INIPath = %q", d.INIPath)
	}
	if d.Restart != RestartDaemon {
		t.Errorf("Restart = %q", d.Restart)
	}
	// Flat file: every field's Section must be "".
	for _, sec := range d.Sections {
		for _, f := range sec.Fields {
			if f.Section != "" {
				t.Errorf("field %s: Section=%q, want \"\" for flat file", f.Name, f.Section)
			}
		}
	}
	if _, ok := Get("ircddbgateway"); !ok {
		t.Fatal("not registered")
	}
}
