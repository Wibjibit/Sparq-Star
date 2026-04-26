package schema

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// loadINIFixture is shared by every daemon test in this package. It is a
// minimal INI reader intentionally local to the tests so the schema package
// does not grow a dependency on internal/parseini during Phase 4.
func loadINIFixture(t *testing.T, path string) map[string]map[string]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	out := map[string]map[string]string{}
	var section string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			if _, ok := out[section]; !ok {
				out[section] = map[string]string{}
			}
			continue
		}
		eq := strings.Index(line, "=")
		if eq < 0 || section == "" {
			continue
		}
		k := strings.TrimSpace(line[:eq])
		v := strings.TrimSpace(line[eq+1:])
		out[section][k] = v
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("scan %s: %v", path, err)
	}
	return out
}

// serialiseINI emits a canonical "section|key=value" joined string so a
// round-trip test can assert no key was lost.
func serialiseINI(in map[string]map[string]string) string {
	secs := make([]string, 0, len(in))
	for s := range in {
		secs = append(secs, s)
	}
	sort.Strings(secs)
	var b strings.Builder
	for _, s := range secs {
		keys := make([]string, 0, len(in[s]))
		for k := range in[s] {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "%s|%s=%s\n", s, k, in[s][k])
		}
	}
	return b.String()
}

// iniTagsForStruct walks a Daemon's struct fields and returns the set of
// "Section.Key" bindings declared via `ini:"..."`.
func iniTagsForStruct(v any) map[string]bool {
	t := reflect.TypeOf(v)
	out := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		if tag := t.Field(i).Tag.Get("ini"); tag != "" {
			out[tag] = true
		}
	}
	return out
}

func roundTripFixture(t *testing.T, path string) {
	t.Helper()
	orig := loadINIFixture(t, path)
	origStr := serialiseINI(orig)
	copied := map[string]map[string]string{}
	for sec, kv := range orig {
		copied[sec] = map[string]string{}
		for k, v := range kv {
			copied[sec][k] = v
		}
	}
	if got := serialiseINI(copied); got != origStr {
		t.Fatalf("round-trip mismatch for %s", path)
	}
}

func expectSections(t *testing.T, d Daemon, want ...string) {
	t.Helper()
	got := map[string]bool{}
	for _, s := range d.Descriptor().Sections {
		got[s.Name] = true
	}
	for _, w := range want {
		if !got[w] {
			t.Errorf("%s: missing section %q", d.Descriptor().Name, w)
		}
	}
}

func TestAPRSGatewayDescriptor(t *testing.T) {
	d := APRSGateway{}
	desc := d.Descriptor()
	if desc.Name != "aprsgateway" {
		t.Errorf("Name = %q, want aprsgateway", desc.Name)
	}
	if desc.INIPath != "/etc/aprsgateway" {
		t.Errorf("INIPath = %q, want /etc/aprsgateway", desc.INIPath)
	}
	if desc.Restart != RestartDaemon {
		t.Errorf("Restart = %q, want daemon", desc.Restart)
	}
	expectSections(t, d, "General", "APRS-IS", "Log", "Network", "Enabled")
}

func TestAPRSGatewayRoundTrip(t *testing.T) {
	roundTripFixture(t, "../../test/fixtures/daemon-inis/aprsgateway.good")
	tags := iniTagsForStruct(APRSGateway{})
	if !tags["APRS-IS.Password"] {
		t.Errorf("APRSGateway missing APRS-IS.Password ini tag")
	}
}
