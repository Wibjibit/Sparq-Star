package schema

import "testing"

func TestTimeServerDescriptor(t *testing.T) {
	d := TimeServer{}.Descriptor()
	if d.Name != "timeserver" {
		t.Errorf("Name = %q", d.Name)
	}
	if d.INIPath != "/etc/timeserver" {
		t.Errorf("INIPath = %q", d.INIPath)
	}
	if d.Restart != RestartDaemon {
		t.Errorf("Restart = %q", d.Restart)
	}
	if len(d.Sections) != 1 {
		t.Errorf("sections = %d, want 1", len(d.Sections))
	}
	if _, ok := Get("timeserver"); !ok {
		t.Fatal("not registered")
	}
}
