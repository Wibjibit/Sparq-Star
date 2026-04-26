package schema

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Wibjibit/Sparq-Star/internal/parseini"
)

// parseiniRoundTrip asserts that parseini.Decode(src) → doc.Encode() is
// byte-identical to src. Covers the six Agent C daemons whose fixture-backed
// round-trip the Phase 4 review matrix flagged as missing. The seven Agent A
// and seven Agent B daemons already have round-trip coverage via
// agentARoundTrip / roundTripFixture helpers.
func parseiniRoundTrip(t *testing.T, fixture string) {
	t.Helper()
	path := filepath.Join("..", "..", "test", "fixtures", "daemon-inis", fixture)
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	doc, err := parseini.Decode(src)
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	got := doc.Encode()
	if string(got) != string(src) {
		t.Fatalf("round-trip mismatch for %s\nwant %d bytes, got %d bytes", path, len(src), len(got))
	}
}

func TestNXDN2DMRRoundTrip(t *testing.T)      { parseiniRoundTrip(t, "nxdn2dmr.good") }
func TestIrcDDBGatewayRoundTrip(t *testing.T) { parseiniRoundTrip(t, "ircddbgateway.good") }
func TestDStarRepeaterRoundTrip(t *testing.T) { parseiniRoundTrip(t, "dstarrepeater.good") }
func TestStarNetServerRoundTrip(t *testing.T) { parseiniRoundTrip(t, "starnetserver.good") }
func TestTimeServerRoundTrip(t *testing.T)    { parseiniRoundTrip(t, "timeserver.good") }
func TestPiStarRemoteRoundTrip(t *testing.T)  { parseiniRoundTrip(t, "pistar-remote.good") }
