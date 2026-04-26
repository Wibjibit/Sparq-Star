package schema

import "testing"

func TestDAPNETGatewayDescriptor(t *testing.T) {
	d := DAPNETGateway{}.Descriptor()
	if d.Name != "dapnetgateway" || d.INIPath != "/etc/dapnet" || d.Restart != RestartDaemon {
		t.Errorf("meta mismatch: %+v", d)
	}
	names := map[string]bool{}
	for _, s := range d.Sections {
		names[s.Name] = true
	}
	for _, want := range []string{"General", "Log", "DAPNET", "GPSD"} {
		if !names[want] {
			t.Errorf("missing section %q", want)
		}
	}
	var foundSecret bool
	for _, s := range d.Sections {
		if s.Name != "DAPNET" {
			continue
		}
		for _, f := range s.Fields {
			if f.Name == "auth_key" {
				if !f.Secret {
					t.Error("auth_key must have Secret=true")
				}
				foundSecret = true
			}
		}
	}
	if !foundSecret {
		t.Error("auth_key field missing from DAPNET section")
	}
}

func TestDAPNETGatewayValidators(t *testing.T) {
	agentAValidateDescriptor(t, DAPNETGateway{}.Descriptor())
}

func TestDAPNETGatewayRoundTrip(t *testing.T) {
	agentARoundTrip(t, "dapnetgateway.good")
}

func TestDAPNETGatewayRegistered(t *testing.T) {
	if _, ok := Get("dapnetgateway"); !ok {
		t.Fatal("dapnetgateway not registered")
	}
}
