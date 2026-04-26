// Package dmr implements the DMR mode page, its mutating API surface, and
// the /events/dmr SSE channel. DMR is the busiest of the MMDVM-family modes
// — a single gateway fans traffic out to up to six networks (BrandMeister,
// TGIF, FreeDMR, DMR+, plus XLX), each with its own enable/disable state
// and, in the XLX case, a reflector-plus-module selector.
//
// Manager is the thin state holder the HTTP handlers and the SSE producer
// both hang off of. It is safe for concurrent use.
package dmr

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/http/handlers"
	"github.com/Wibjibit/Sparq-Star/internal/parseini"
)

// DefaultRemoteCommandPort is the DMRGateway RemoteCommand UDP port when
// the INI does not override it (see [Remote Control] Port in /etc/dmrgateway).
const DefaultRemoteCommandPort = 7643

// Networks is the closed set of DMR network identifiers the helper's
// dmr_net_disabled flag accepts (mirrors the Rust-side charset
// [A-Za-z0-9_+]). Keep this in sync with the helper protocol enum.
var Networks = []string{"BM", "TGIF", "FreeDMR", "XLX", "DMR+"}

// Helper is the narrow subset of *helperclient.Client the DMR manager needs.
// Tests inject a fake; production code gets *helperclient.Client which
// satisfies this interface directly.
type Helper interface {
	ConfigWrite(ctx context.Context, args helperclient.ConfigWriteArgs) (*helperclient.ConfigWriteResult, error)
	ModemRemoteCommand(ctx context.Context, args helperclient.RcArgs) (*helperclient.RcResult, error)
	ModeFlagSet(ctx context.Context, args helperclient.ModeFlagSetArgs) (*helperclient.ModeFlagSetResult, error)
}

// Manager owns DMR-specific business logic. It is the surface unit tests
// target; HTTP handlers are thin adapters over it.
type Manager struct {
	helper Helper
	ini    handlers.INISource
	log    *slog.Logger

	mu          sync.Mutex
	cachedRCPort uint16
}

// NewManager builds a Manager. All fields may be nil in tests that only
// exercise a subset of the code paths.
func NewManager(h Helper, ini handlers.INISource, log *slog.Logger) *Manager {
	if log == nil {
		log = slog.Default()
	}
	return &Manager{helper: h, ini: ini, log: log}
}

// IsValidNetwork reports whether netID is in the closed Networks set.
// Match is case-sensitive — legacy WPSD writes the tokens verbatim and the
// helper's flag-file path depends on the exact casing.
func IsValidNetwork(netID string) bool {
	for _, n := range Networks {
		if n == netID {
			return true
		}
	}
	return false
}

// Enable clears the per-network disabled flag file
// (/etc/.dmr-<netID>_disabled) via the helper. Persistent across reboots.
func (m *Manager) Enable(ctx context.Context, netID string) error {
	if !IsValidNetwork(netID) {
		return fmt.Errorf("dmr: unknown network %q", netID)
	}
	if m.helper == nil {
		return errors.New("dmr: helper not wired")
	}
	_, err := m.helper.ModeFlagSet(ctx, helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewDmrNetDisabledFlag(netID),
		Value: false,
	})
	return err
}

// Disable creates the per-network disabled flag file via the helper.
func (m *Manager) Disable(ctx context.Context, netID string) error {
	if !IsValidNetwork(netID) {
		return fmt.Errorf("dmr: unknown network %q", netID)
	}
	if m.helper == nil {
		return errors.New("dmr: helper not wired")
	}
	_, err := m.helper.ModeFlagSet(ctx, helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewDmrNetDisabledFlag(netID),
		Value: true,
	})
	return err
}

// LinkXLX points DMRGateway's [XLX Network] at a specific reflector +
// module. Mirrors legacy WPSD's sed-and-restart (evidence:
// WPSD-WebCode/admin/dmr_manager.php:397-400) but goes through the typed
// ConfigWrite path so the helper handles the restart cascade.
//
// startup is the reflector ID (e.g. 950 for XLX950) — the value that
// appears as `Startup=` in /etc/dmrgateway. module is a single uppercase
// letter A-Z; "@" is reserved for the unlinked state and not accepted here.
func (m *Manager) LinkXLX(ctx context.Context, startup int, module string) error {
	if m.helper == nil {
		return errors.New("dmr: helper not wired")
	}
	if m.ini == nil {
		return errors.New("dmr: ini source not wired")
	}
	if startup <= 0 {
		return fmt.Errorf("dmr: startup reflector id must be positive, got %d", startup)
	}
	if len(module) != 1 || module[0] < 'A' || module[0] > 'Z' {
		return fmt.Errorf("dmr: module must be a single A-Z letter, got %q", module)
	}
	return m.rewriteXLX(ctx, fmt.Sprintf("%d", startup), module)
}

// UnlinkXLX sets the XLX module to "@" (the upstream sentinel for
// "unlinked") without touching Startup. This mirrors the legacy WPSD
// "None (Unlink)" path.
func (m *Manager) UnlinkXLX(ctx context.Context) error {
	if m.helper == nil {
		return errors.New("dmr: helper not wired")
	}
	if m.ini == nil {
		return errors.New("dmr: ini source not wired")
	}
	return m.rewriteXLX(ctx, "", "@")
}

// rewriteXLX loads /etc/dmrgateway, mutates the [XLX Network] Module /
// Startup keys, and ships the whole INI through ConfigWrite. Startup is
// only updated when non-empty (unlink leaves it alone, matching legacy
// WPSD's sed path).
func (m *Manager) rewriteXLX(ctx context.Context, startup, module string) error {
	raw, err := m.ini.Read("dmrgateway")
	if err != nil {
		return fmt.Errorf("dmr: read dmrgateway ini: %w", err)
	}
	doc, err := parseini.Decode(raw)
	if err != nil {
		return fmt.Errorf("dmr: decode dmrgateway ini: %w", err)
	}
	doc.Set("XLX Network", "Module", module)
	if startup != "" {
		doc.Set("XLX Network", "Startup", startup)
	}
	_, err = m.helper.ConfigWrite(ctx, helperclient.ConfigWriteArgs{
		Writes: []helperclient.ConfigWriteEntry{{
			Target:  "dmrgateway",
			INI:     string(doc.Encode()),
			Restart: "daemon",
		}},
		RequestID: "dmr-xlx-" + module,
	})
	return err
}

// RemoteCommandPort returns the cached RemoteCommand UDP port for
// DMRGateway, reading it from the INI on first use and defaulting to 7643
// when the key is missing or invalid.
func (m *Manager) RemoteCommandPort() uint16 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cachedRCPort != 0 {
		return m.cachedRCPort
	}
	port := uint16(DefaultRemoteCommandPort)
	if m.ini != nil {
		if raw, err := m.ini.Read("dmrgateway"); err == nil {
			if doc, err := parseini.Decode(raw); err == nil {
				if v, ok := doc.Get("Remote Control", "Port"); ok {
					if p := parsePort(v); p != 0 {
						port = p
					}
				}
			}
		}
	}
	m.cachedRCPort = port
	return port
}

// Status issues a DmrStatus RemoteCommand and returns the raw ASCII reply.
// Empty string with nil error means the helper accepted the send but there
// was no reply payload (unusual; callers should treat as "unknown").
func (m *Manager) Status(ctx context.Context) (string, error) {
	if m.helper == nil {
		return "", errors.New("dmr: helper not wired")
	}
	res, err := m.helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonDmrgateway,
		Port:   m.RemoteCommandPort(),
		Verb:   helperclient.VerbDmrStatus(),
	})
	if err != nil {
		return "", err
	}
	return res.ReplyRaw, nil
}

func parsePort(s string) uint16 {
	s = strings.TrimSpace(s)
	var out uint32
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		out = out*10 + uint32(r-'0')
		if out > 65535 {
			return 0
		}
	}
	return uint16(out)
}
