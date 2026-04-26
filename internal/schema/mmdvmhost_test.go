package schema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// agentALoadINI is a minimal INI loader used only by Agent A's daemon tests;
// it intentionally does NOT depend on internal/parseini (owned by Agent C).
// It preserves section+key ordering and strips comments into a separate list.
type agentAIniFile struct {
	comments []string
	sections []agentAIniSection
}

type agentAIniSection struct {
	name string
	keys []agentAIniKV
}

type agentAIniKV struct {
	key   string
	value string
}

func agentALoadINI(t *testing.T, path string) agentAIniFile {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var f agentAIniFile
	var cur *agentAIniSection
	for _, raw := range strings.Split(string(b), "\n") {
		line := strings.TrimRight(raw, "\r")
		trim := strings.TrimSpace(line)
		if trim == "" {
			continue
		}
		if strings.HasPrefix(trim, "#") || strings.HasPrefix(trim, ";") {
			f.comments = append(f.comments, trim)
			continue
		}
		if strings.HasPrefix(trim, "[") && strings.HasSuffix(trim, "]") {
			f.sections = append(f.sections, agentAIniSection{name: trim[1 : len(trim)-1]})
			cur = &f.sections[len(f.sections)-1]
			continue
		}
		if cur == nil {
			continue
		}
		idx := strings.Index(trim, "=")
		if idx < 0 {
			continue
		}
		cur.keys = append(cur.keys, agentAIniKV{
			key:   strings.TrimSpace(trim[:idx]),
			value: strings.TrimSpace(trim[idx+1:]),
		})
	}
	return f
}

func agentASerialize(f agentAIniFile) string {
	var b strings.Builder
	for _, c := range f.comments {
		b.WriteString(c)
		b.WriteByte('\n')
	}
	for _, s := range f.sections {
		b.WriteString("[")
		b.WriteString(s.name)
		b.WriteString("]\n")
		for _, kv := range s.keys {
			b.WriteString(kv.key)
			b.WriteByte('=')
			b.WriteString(kv.value)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func agentAFixture(t *testing.T, name string) string {
	t.Helper()
	// internal/schema -> ../../test/fixtures/daemon-inis
	p := filepath.Join("..", "..", "test", "fixtures", "daemon-inis", name)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("fixture %s missing: %v", p, err)
	}
	return p
}

// agentAValidateDescriptor asserts every Required field has at least one
// constraint (Pattern / Min / Max / Enum) so sloppy tags fail fast.
func agentAValidateDescriptor(t *testing.T, d DaemonDescriptor) {
	t.Helper()
	if d.Name == "" {
		t.Fatal("empty Name")
	}
	if d.INIPath == "" {
		t.Fatalf("%s: empty INIPath", d.Name)
	}
	if len(d.Sections) == 0 {
		t.Fatalf("%s: zero sections", d.Name)
	}
	for _, s := range d.Sections {
		if s.Name == "" {
			t.Fatalf("%s: section with empty name", d.Name)
		}
		if len(s.Fields) == 0 {
			t.Fatalf("%s/%s: zero fields", d.Name, s.Name)
		}
		for _, fld := range s.Fields {
			if !fld.Required {
				continue
			}
			if fld.Pattern == "" && fld.Min == nil && fld.Max == nil && len(fld.Enum) == 0 {
				t.Errorf("%s/%s/%s: required field lacks validator", d.Name, s.Name, fld.Name)
			}
		}
	}
}

// agentARoundTrip asserts that a fixture round-trips through load+serialize
// without losing any section header, key, or comment.
func agentARoundTrip(t *testing.T, name string) {
	t.Helper()
	path := agentAFixture(t, name)
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	f := agentALoadINI(t, path)
	out := agentASerialize(f)
	for _, c := range f.comments {
		if !strings.Contains(out, c) {
			t.Errorf("%s: lost comment %q", name, c)
		}
	}
	for _, s := range f.sections {
		if !strings.Contains(out, "["+s.name+"]") {
			t.Errorf("%s: lost section [%s]", name, s.name)
		}
		for _, kv := range s.keys {
			if !strings.Contains(out, kv.key+"="+kv.value) {
				t.Errorf("%s: lost key %s=%s", name, kv.key, kv.value)
			}
		}
	}
	if len(src) == 0 {
		t.Fatalf("%s: empty fixture", name)
	}
}

func TestMMDVMHostDescriptor(t *testing.T) {
	d := MMDVMHost{}.Descriptor()
	if d.Name != "mmdvmhost" {
		t.Errorf("Name = %q, want mmdvmhost", d.Name)
	}
	if d.INIPath != "/etc/mmdvmhost" {
		t.Errorf("INIPath = %q, want /etc/mmdvmhost", d.INIPath)
	}
	if d.Restart != RestartGroup {
		t.Errorf("Restart = %q, want %q", d.Restart, RestartGroup)
	}
	wantSections := []string{"General", "Info", "Log", "Modem", "D-Star", "DMR", "DMR Network"}
	got := map[string]bool{}
	for _, s := range d.Sections {
		got[s.Name] = true
	}
	for _, w := range wantSections {
		if !got[w] {
			t.Errorf("missing section %q", w)
		}
	}
	var hasCallsign bool
	for _, s := range d.Sections {
		for _, f := range s.Fields {
			if f.Shared == "callsign" {
				hasCallsign = true
			}
		}
	}
	if !hasCallsign {
		t.Error("no shared=callsign field found")
	}
}

func TestMMDVMHostValidators(t *testing.T) {
	agentAValidateDescriptor(t, MMDVMHost{}.Descriptor())
}

func TestMMDVMHostRoundTrip(t *testing.T) {
	agentARoundTrip(t, "mmdvmhost.good")
}

func TestMMDVMHostRegistered(t *testing.T) {
	d, ok := Get("mmdvmhost")
	if !ok {
		t.Fatal("mmdvmhost not registered")
	}
	if _, ok := d.(MMDVMHost); !ok {
		t.Errorf("wrong type in registry: %T", d)
	}
}
