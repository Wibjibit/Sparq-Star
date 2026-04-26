package schema

import "testing"

func TestDStarRepeaterDescriptor(t *testing.T) {
	d := DStarRepeater{}.Descriptor()
	if d.Name != "dstarrepeater" {
		t.Errorf("Name = %q", d.Name)
	}
	if d.INIPath != "/etc/dstarrepeater" {
		t.Errorf("INIPath = %q", d.INIPath)
	}
	if d.Restart != RestartDaemon {
		t.Errorf("Restart = %q", d.Restart)
	}
	for _, sec := range d.Sections {
		for _, f := range sec.Fields {
			if f.Section != "" {
				t.Errorf("field %s: Section=%q, want \"\"", f.Name, f.Section)
			}
		}
	}
	if _, ok := Get("dstarrepeater"); !ok {
		t.Fatal("not registered")
	}
}
