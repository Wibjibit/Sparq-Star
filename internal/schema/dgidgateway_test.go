package schema

import "testing"

func TestDGIdGatewayDescriptor(t *testing.T) {
	d := DGIdGateway{}.Descriptor()
	if d.Name != "dgidgateway" || d.INIPath != "/etc/dgidgateway" || d.Restart != RestartDaemon {
		t.Errorf("meta mismatch: %+v", d)
	}
	names := map[string]bool{}
	for _, s := range d.Sections {
		names[s.Name] = true
	}
	for _, want := range []string{"General", "Info", "Log", "YSF Network", "FCS Network", "IMRS Network", "Enabled"} {
		if !names[want] {
			t.Errorf("missing section %q", want)
		}
	}
}

func TestDGIdGatewayValidators(t *testing.T) {
	agentAValidateDescriptor(t, DGIdGateway{}.Descriptor())
}

func TestDGIdGatewayRoundTrip(t *testing.T) {
	agentARoundTrip(t, "dgidgateway.good")
}

func TestDGIdGatewayRegistered(t *testing.T) {
	if _, ok := Get("dgidgateway"); !ok {
		t.Fatal("dgidgateway not registered")
	}
}
