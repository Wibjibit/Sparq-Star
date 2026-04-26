// Package nxdn owns the /modes/nxdn surface: the talkgroup picker page,
// the link / unlink / enable / disable API routes, and the /events/nxdn
// SSE channel that streams live link state derived from the
// NXDNGateway-YYYY-MM-DD.log tail.
//
// All privileged operations (UDP RemoteCommand to NXDNGateway, flag-file
// touches for enable/disable) route through helperclient — this package
// never shells out and never writes to /etc directly.
package nxdn

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/parseini"
)

// Default RemoteCommand port for NXDNGateway. Overridden by the value
// read from /etc/nxdngateway [Remote Commands] Port when present.
const defaultRemoteCommandPort uint16 = 6075

// UnlinkTalkGroup is the sentinel TG the NXDN RemoteCommand protocol
// interprets as "unlink" — literal `TalkGroup 9999`, per
// wpsd-nxdnlink:46 in legacy WPSD.
const UnlinkTalkGroup uint32 = 9999

// TG range is the NXDN talkgroup validity window. 1-65519 per NXDN
// convention (16-bit minus reserved high values). 9999 is reserved as
// the unlink sentinel.
const (
	minTalkGroup uint32 = 1
	maxTalkGroup uint32 = 65519
)

// Host is one reflector row parsed from NXDNHosts.txt. The file uses
// whitespace-separated tokens: `<TGID> <Name> <Host> <Port>` (plus
// extras); we only surface TGID and Name in the picker.
type Host struct {
	TGID uint32
	Name string
}

// Manager is the stateful core of the NXDN mode package. It is created
// once in Register and holds the shared Deps plus anything else the
// handlers need (currently just the RemoteCommand port resolved from
// INI and the logger).
type Manager struct {
	deps modes.Deps
	port uint16
}

// newManager builds a Manager. It is fail-open: an unreadable INI falls
// back to defaultRemoteCommandPort so the UI can still render and
// surface a meaningful error when the operator actually tries to link.
func newManager(deps modes.Deps) *Manager {
	m := &Manager{deps: deps, port: defaultRemoteCommandPort}
	if p, err := m.readRemotePort(); err == nil && p != 0 {
		m.port = p
	}
	return m
}

// readRemotePort pulls `[Remote Commands] Port` out of the on-disk
// nxdngateway INI. Missing / unparseable keys fall back to the default.
func (m *Manager) readRemotePort() (uint16, error) {
	if m.deps.INISource == nil {
		return 0, errors.New("nxdn: INISource nil")
	}
	raw, err := m.deps.INISource.Read("nxdngateway")
	if err != nil {
		return 0, err
	}
	doc, err := parseini.Decode(raw)
	if err != nil {
		return 0, err
	}
	v, ok := doc.Get("Remote Commands", "Port")
	if !ok {
		return 0, errors.New("nxdn: no [Remote Commands] Port")
	}
	n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 16)
	if err != nil {
		return 0, err
	}
	return uint16(n), nil
}

// loadHosts reads NXDNHosts.txt from HostlistsDir and parses it into a
// slice of Host rows. Comments (# prefix) and blank lines are skipped.
// A local override file NXDNHostsLocal.txt is appended when present,
// mirroring legacy WPSD behaviour (nxdn_manager.php:203).
func (m *Manager) loadHosts() ([]Host, error) {
	dir := m.deps.HostlistsDir
	if dir == "" {
		return nil, errors.New("nxdn: HostlistsDir empty")
	}
	hosts, err := parseHostsFile(filepath.Join(dir, "NXDNHosts.txt"))
	if err != nil {
		return nil, err
	}
	if extra, err := parseHostsFile(filepath.Join(dir, "NXDNHostsLocal.txt")); err == nil {
		hosts = append(hosts, extra...)
	}
	return hosts, nil
}

// parseHostsFile returns the Hosts in `path`, or an error if the file
// cannot be read. A non-existent file returns os.ErrNotExist so callers
// can distinguish "no local overrides" from "parse error".
func parseHostsFile(path string) ([]Host, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return parseHosts(f), nil
}

// parseHosts splits each line on whitespace and keeps rows whose first
// token is a numeric TGID. Matches the legacy `preg_split('/\s+/', ...)`
// behaviour in nxdn_manager.php.
func parseHosts(r io.Reader) []Host {
	out := []Host{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		n, err := strconv.ParseUint(fields[0], 10, 32)
		if err != nil {
			continue
		}
		out = append(out, Host{TGID: uint32(n), Name: fields[1]})
	}
	return out
}

// parseHostsBytes is a test helper that parses a byte slice.
func parseHostsBytes(b []byte) []Host { return parseHosts(bytes.NewReader(b)) }

// validateTalkGroup enforces the 1..65519 NXDN range. The unlink
// sentinel 9999 is allowed by the wire protocol but not the link API —
// operators unlink via POST /api/v1/modes/nxdn/unlink.
func validateTalkGroup(tg uint32) error {
	if tg < minTalkGroup || tg > maxTalkGroup {
		return fmt.Errorf("nxdn: talkgroup %d outside 1..%d", tg, maxTalkGroup)
	}
	return nil
}

// link issues the RemoteCommand UDP `TalkGroup <n>` via helperclient.
func (m *Manager) link(ctx context.Context, tg uint32) error {
	if err := validateTalkGroup(tg); err != nil {
		return err
	}
	if m.deps.Helper == nil {
		return errors.New("nxdn: helper not wired")
	}
	_, err := m.deps.Helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonNxdngateway,
		Port:   m.port,
		Verb:   helperclient.VerbNxdnTalkGroup(tg),
	})
	return err
}

// unlink issues `TalkGroup 9999` (the NXDN unlink sentinel).
func (m *Manager) unlink(ctx context.Context) error {
	if m.deps.Helper == nil {
		return errors.New("nxdn: helper not wired")
	}
	_, err := m.deps.Helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonNxdngateway,
		Port:   m.port,
		Verb:   helperclient.VerbNxdnUnlink(),
	})
	return err
}

// setEnabled toggles the `/etc/nxdn_paused` flag via ModeFlagSet.
// enabled=true removes the flag; enabled=false creates it.
func (m *Manager) setEnabled(ctx context.Context, enabled bool) error {
	if m.deps.Helper == nil {
		return errors.New("nxdn: helper not wired")
	}
	_, err := m.deps.Helper.ModeFlagSet(ctx, helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewModePausedFlag(helperclient.ModeNxdn),
		Value: !enabled,
	})
	return err
}
