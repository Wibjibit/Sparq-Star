package sysinfo

import (
	"testing"
	"time"
)

func TestReadUptime_HappyPath(t *testing.T) {
	d, err := readUptimeAt(hostAFixture)
	if err != nil {
		t.Fatalf("readUptimeAt: %v", err)
	}
	// 864000.42 seconds = 864000420ms; allow a small float slop.
	want := 864000*time.Second + 420*time.Millisecond
	if d < want-5*time.Millisecond || d > want+5*time.Millisecond {
		t.Errorf("uptime = %s, want ~%s", d, want)
	}
}

func TestReadUptime_SmallValue(t *testing.T) {
	d, err := readUptimeAt("testdata/proc-fixtures/host-no-thermal")
	if err != nil {
		t.Fatalf("readUptimeAt: %v", err)
	}
	want := 120*time.Second + 500*time.Millisecond
	if d < want-5*time.Millisecond || d > want+5*time.Millisecond {
		t.Errorf("uptime = %s, want ~%s", d, want)
	}
}

func TestReadUptime_MissingFile(t *testing.T) {
	if _, err := readUptimeAt("testdata/does-not-exist"); err == nil {
		t.Fatal("expected error")
	}
}
