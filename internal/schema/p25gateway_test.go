package schema

import "testing"

func TestP25GatewayDescriptor(t *testing.T) {
	d := P25Gateway{}.Descriptor()
	if d.Name != "p25gateway" || d.INIPath != "/etc/p25gateway" || d.Restart != RestartDaemon {
		t.Errorf("meta mismatch: %+v", d)
	}
	names := map[string]bool{}
	for _, s := range d.Sections {
		names[s.Name] = true
	}
	for _, want := range []string{"General", "Id Lookup", "Log", "Network", "Remote Commands"} {
		if !names[want] {
			t.Errorf("missing section %q", want)
		}
	}
}

func TestP25GatewayValidators(t *testing.T) {
	agentAValidateDescriptor(t, P25Gateway{}.Descriptor())
}

func TestP25GatewayRoundTrip(t *testing.T) {
	agentARoundTrip(t, "p25gateway.good")
}

func TestP25GatewayRegistered(t *testing.T) {
	if _, ok := Get("p25gateway"); !ok {
		t.Fatal("p25gateway not registered")
	}
}
