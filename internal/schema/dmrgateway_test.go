package schema

import "testing"

func TestDMRGatewayDescriptor(t *testing.T) {
	d := DMRGateway{}.Descriptor()
	if d.Name != "dmrgateway" || d.INIPath != "/etc/dmrgateway" || d.Restart != RestartDaemon {
		t.Errorf("meta mismatch: %+v", d)
	}
	names := map[string]bool{}
	for _, s := range d.Sections {
		names[s.Name] = true
	}
	for _, want := range []string{"General", "Log", "Info", "XLX Network", "DMR Network 1", "APRS"} {
		if !names[want] {
			t.Errorf("missing section %q", want)
		}
	}
}

func TestDMRGatewayValidators(t *testing.T) {
	agentAValidateDescriptor(t, DMRGateway{}.Descriptor())
}

func TestDMRGatewayRoundTrip(t *testing.T) {
	agentARoundTrip(t, "dmrgateway.good")
}

func TestDMRGatewayRegistered(t *testing.T) {
	if _, ok := Get("dmrgateway"); !ok {
		t.Fatal("dmrgateway not registered")
	}
}
