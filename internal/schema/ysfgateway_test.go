package schema

import "testing"

func TestYSFGatewayDescriptor(t *testing.T) {
	d := YSFGateway{}.Descriptor()
	if d.Name != "ysfgateway" || d.INIPath != "/etc/ysfgateway" || d.Restart != RestartDaemon {
		t.Errorf("meta mismatch: %+v", d)
	}
	names := map[string]bool{}
	for _, s := range d.Sections {
		names[s.Name] = true
	}
	for _, want := range []string{"General", "Info", "Log", "Network", "YSF Network", "FCS Network"} {
		if !names[want] {
			t.Errorf("missing section %q", want)
		}
	}
}

func TestYSFGatewayValidators(t *testing.T) {
	agentAValidateDescriptor(t, YSFGateway{}.Descriptor())
}

func TestYSFGatewayRoundTrip(t *testing.T) {
	agentARoundTrip(t, "ysfgateway.good")
}

func TestYSFGatewayRegistered(t *testing.T) {
	if _, ok := Get("ysfgateway"); !ok {
		t.Fatal("ysfgateway not registered")
	}
}
