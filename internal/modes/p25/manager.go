// Package p25 implements the P25 (Project 25) mode sub-package. It mounts the
// GET /modes/p25 page, the /api/v1/modes/p25/{enable,disable,link,unlink}
// JSON API, and the GET /events/p25 SSE channel.
//
// Link semantics mirror legacy WPSD's wpsd-p25link: a P25 link is a
// TalkGroup selection delivered to P25Gateway over its Remote Commands UDP
// port. To unlink, we send `TalkGroup 9999` (the P25 "disconnected" TG), NOT
// the literal string "unlink" — see wpsd-p25link line 46 and the
// P25TalkGroup(9999) path taken by the legacy PHP on the UNLINK button.
package p25

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/parseini"
)

// P25Gateway's default Remote Commands UDP port when the [Remote Commands]
// Port key is absent from /etc/p25gateway. Matches MMDVMHost project
// defaults; overridden when the INI carries a different value.
const defaultP25RemotePort uint16 = 6074

// P25 TalkGroup numbers are 24-bit (ref: P25 Common Air Interface, and the
// DMR-style TGID convention preserved by P25Gateway). 9999 is the
// reserved "parrot"/"unlink" target used by the P25Gateway daemon.
const (
	minTG        uint32 = 1
	maxTG        uint32 = 16777215
	unlinkTG     uint32 = 9999
	p25gwININame        = "p25gateway"
)

// Manager is the orchestration layer for the P25 mode. It delegates
// privileged operations (UDP sends, flag-file writes) to the helper and
// reads from the INISource to discover the live Remote Commands port.
type Manager struct {
	deps modes.Deps
}

// NewManager builds a Manager around the shared Deps from the parent app.
func NewManager(deps modes.Deps) *Manager {
	return &Manager{deps: deps}
}

// ValidateTG checks that tg is in the P25 24-bit TG range. 9999 is valid
// and treated the same as any other TG — the UI uses Unlink instead.
func ValidateTG(tg uint32) error {
	if tg < minTG || tg > maxTG {
		return fmt.Errorf("p25: talkgroup %d out of range [%d, %d]", tg, minTG, maxTG)
	}
	return nil
}

// ParseTG parses a user-supplied TG token, rejecting blank/non-numeric
// input before the helper sees it.
func ParseTG(s string) (uint32, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("p25: talkgroup required")
	}
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("p25: talkgroup not numeric: %w", err)
	}
	if err := ValidateTG(uint32(n)); err != nil {
		return 0, err
	}
	return uint32(n), nil
}

// RemotePort returns the P25Gateway [Remote Commands] Port read from
// /etc/p25gateway via the INISource. Falls back to defaultP25RemotePort when
// the INI is missing, unreadable, or lacks the key.
func (m *Manager) RemotePort() uint16 {
	if m.deps.INISource == nil {
		return defaultP25RemotePort
	}
	raw, err := m.deps.INISource.Read(p25gwININame)
	if err != nil {
		return defaultP25RemotePort
	}
	doc, err := parseini.Decode(raw)
	if err != nil {
		return defaultP25RemotePort
	}
	v, ok := doc.Get("Remote Commands", "Port")
	if !ok {
		return defaultP25RemotePort
	}
	n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 16)
	if err != nil || n == 0 {
		return defaultP25RemotePort
	}
	return uint16(n)
}

// Link sends a TalkGroup <tg> RemoteCommand to P25Gateway.
func (m *Manager) Link(ctx context.Context, tg uint32) error {
	if err := ValidateTG(tg); err != nil {
		return err
	}
	if m.deps.Helper == nil {
		return errors.New("p25: helper not wired")
	}
	_, err := m.deps.Helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonP25gateway,
		Port:   m.RemotePort(),
		Verb:   helperclient.VerbP25TalkGroup(tg),
	})
	return err
}

// Unlink sends TalkGroup 9999 to P25Gateway — the on-wire form of
// "disconnect from current reflector" per wpsd-p25link:46.
func (m *Manager) Unlink(ctx context.Context) error {
	if m.deps.Helper == nil {
		return errors.New("p25: helper not wired")
	}
	_, err := m.deps.Helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonP25gateway,
		Port:   m.RemotePort(),
		Verb:   helperclient.VerbP25Unlink(),
	})
	return err
}

// SetEnabled toggles the /etc/p25_paused flag file via the helper. A
// true value means "enable P25" (remove the _paused flag); false means
// pause (create the flag). Matches the ModeFlagSet convention used by the
// other mode packages.
func (m *Manager) SetEnabled(ctx context.Context, enabled bool) error {
	if m.deps.Helper == nil {
		return errors.New("p25: helper not wired")
	}
	_, err := m.deps.Helper.ModeFlagSet(ctx, helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewModePausedFlag(helperclient.ModeP25),
		Value: !enabled,
	})
	return err
}
