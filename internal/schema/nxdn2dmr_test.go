package schema

import "testing"

func TestNXDN2DMRDescriptor(t *testing.T) {
	d := NXDN2DMR{}.Descriptor()
	if d.Name != "nxdn2dmr" {
		t.Errorf("Name = %q", d.Name)
	}
	if d.INIPath != "/etc/nxdn2dmr" {
		t.Errorf("INIPath = %q", d.INIPath)
	}
	if d.Restart != RestartDaemon {
		t.Errorf("Restart = %q", d.Restart)
	}
	if len(d.Sections) == 0 {
		t.Fatal("no sections")
	}
	// Must register.
	if _, ok := Get("nxdn2dmr"); !ok {
		t.Fatal("not registered")
	}
}
