package sysinfo

import "testing"

func TestReadNetwork_FiltersLoAndDocker(t *testing.T) {
	nets, err := readNetworkAt(hostAFixture)
	if err != nil {
		t.Fatalf("readNetworkAt: %v", err)
	}
	// eth0 + wlan0 only; lo and docker0 must be filtered.
	if len(nets) != 2 {
		t.Fatalf("got %d interfaces, want 2: %+v", len(nets), nets)
	}
	byName := map[string]InterfaceStat{}
	for _, n := range nets {
		byName[n.Name] = n
	}
	eth0, ok := byName["eth0"]
	if !ok {
		t.Fatal("eth0 missing")
	}
	if eth0.RxBytes != 1000000 || eth0.TxBytes != 500000 {
		t.Errorf("eth0 = %+v", eth0)
	}
	wlan0, ok := byName["wlan0"]
	if !ok {
		t.Fatal("wlan0 missing")
	}
	if wlan0.RxBytes != 250000 || wlan0.TxBytes != 125000 {
		t.Errorf("wlan0 = %+v", wlan0)
	}
	if _, present := byName["lo"]; present {
		t.Error("lo must be filtered")
	}
	if _, present := byName["docker0"]; present {
		t.Error("docker0 must be filtered")
	}
}

func TestReadNetwork_MissingSysClassNet(t *testing.T) {
	// A dev host without /sys/class/net should degrade to an empty slice,
	// not an error, so Snapshot still produces a valid frame.
	nets, err := readNetworkAt("testdata/does-not-exist")
	if err != nil {
		t.Fatalf("expected nil err for missing /sys/class/net, got %v", err)
	}
	if nets != nil && len(nets) != 0 {
		t.Errorf("expected empty slice, got %+v", nets)
	}
}

func TestSkipInterface(t *testing.T) {
	cases := map[string]bool{
		"eth0":    false,
		"wlan0":   false,
		"lo":      true,
		"docker0": true,
		"docker":  true,
		"dockerX": true,
	}
	for name, want := range cases {
		if got := skipInterface(name); got != want {
			t.Errorf("skipInterface(%q) = %v, want %v", name, got, want)
		}
	}
}
