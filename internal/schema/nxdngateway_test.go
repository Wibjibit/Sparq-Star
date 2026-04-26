package schema

import "testing"

func TestNXDNGatewayDescriptor(t *testing.T) {
	d := NXDNGateway{}.Descriptor()
	if d.Name != "nxdngateway" || d.INIPath != "/etc/nxdngateway" || d.Restart != RestartDaemon {
		t.Errorf("meta mismatch: %+v", d)
	}
	names := map[string]bool{}
	for _, s := range d.Sections {
		names[s.Name] = true
	}
	for _, want := range []string{"General", "Info", "APRS", "Id Lookup", "Network"} {
		if !names[want] {
			t.Errorf("missing section %q", want)
		}
	}
}

func TestNXDNGatewayValidators(t *testing.T) {
	agentAValidateDescriptor(t, NXDNGateway{}.Descriptor())
}

func TestNXDNGatewayRoundTrip(t *testing.T) {
	agentARoundTrip(t, "nxdngateway.good")
}

func TestNXDNGatewayRegistered(t *testing.T) {
	if _, ok := Get("nxdngateway"); !ok {
		t.Fatal("nxdngateway not registered")
	}
}
