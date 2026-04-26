package schema

import "testing"

func TestStarNetServerDescriptor(t *testing.T) {
	d := StarNetServer{}.Descriptor()
	if d.Name != "starnetserver" {
		t.Errorf("Name = %q", d.Name)
	}
	if d.INIPath != "/etc/starnetserver" {
		t.Errorf("INIPath = %q", d.INIPath)
	}
	if d.Restart != RestartDaemon {
		t.Errorf("Restart = %q", d.Restart)
	}
	// Expect 7 virtual sections: General, ircddb, StarNet1..5.
	if len(d.Sections) != 7 {
		t.Errorf("sections = %d, want 7", len(d.Sections))
	}
	if _, ok := Get("starnetserver"); !ok {
		t.Fatal("not registered")
	}
}
