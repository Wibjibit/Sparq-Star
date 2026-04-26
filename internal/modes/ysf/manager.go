package ysf

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	httphandlers "github.com/Wibjibit/Sparq-Star/internal/http/handlers"
	"github.com/Wibjibit/Sparq-Star/internal/parseini"
)

// defaultRemoteCommandPort is the YSFGateway [Remote Commands] Port as
// shipped by upstream. Overrideable via /etc/ysfgateway.
const defaultRemoteCommandPort uint16 = 6073

// reflectorIDRegex mirrors the newtype validation the Rust helper enforces
// on YsfReflectorId / FcsReflectorId: exactly five decimal digits. The Go
// layer rejects malformed input here so we don't waste a Unix-socket round
// trip on a guaranteed reject.
var reflectorIDRegex = regexp.MustCompile(`^[0-9]{5}$`)

// linkClient is the helperclient surface manager depends on. Narrow so tests
// inject a fake without standing up a Unix socket. *helperclient.Client
// satisfies it directly.
type linkClient interface {
	ModemRemoteCommand(ctx context.Context, args helperclient.RcArgs) (*helperclient.RcResult, error)
	ModeFlagSet(ctx context.Context, args helperclient.ModeFlagSetArgs) (*helperclient.ModeFlagSetResult, error)
}

// manager holds the business logic for link / unlink / enable / disable. It
// is constructed once inside Register and shared by the HTTP handlers.
type manager struct {
	helper       linkClient
	iniSource    httphandlers.INISource
	hostlistsDir string
	log          *slog.Logger
}

// remoteCommandPort reads YSFGateway's [Remote Commands] Port from its INI
// if available; otherwise returns the shipped default. Failures downgrade
// to the default rather than surfacing an error — the helper will reject a
// zero port at the socket boundary anyway.
func (m *manager) remoteCommandPort() uint16 {
	if m.iniSource == nil {
		return defaultRemoteCommandPort
	}
	raw, err := m.iniSource.Read("ysfgateway")
	if err != nil {
		return defaultRemoteCommandPort
	}
	doc, err := parseini.Decode(raw)
	if err != nil {
		return defaultRemoteCommandPort
	}
	v, ok := doc.Get("Remote Commands", "Port")
	if !ok || v == "" {
		return defaultRemoteCommandPort
	}
	n, err := strconv.ParseUint(v, 10, 16)
	if err != nil || n == 0 {
		return defaultRemoteCommandPort
	}
	return uint16(n)
}

// linkYSF issues a LinkYSF <id> UDP verb via the helper. id must be exactly
// five decimal digits; returns ErrInvalidReflector otherwise. The helper
// fires and forgets — callers must rely on the SSE producer's log tail to
// confirm the reflector picked up the link.
func (m *manager) linkYSF(ctx context.Context, id string) error {
	if m.helper == nil {
		return errors.New("ysf: helper not wired")
	}
	if !reflectorIDRegex.MatchString(id) {
		return ErrInvalidReflector
	}
	n, _ := strconv.ParseUint(id, 10, 32)
	_, err := m.helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonYsfgateway,
		Port:   m.remoteCommandPort(),
		Verb:   helperclient.VerbYsfLinkYsf(uint32(n)),
	})
	return err
}

// linkFCS issues a LinkFCS <id> UDP verb via the helper. Same constraints
// as linkYSF.
func (m *manager) linkFCS(ctx context.Context, id string) error {
	if m.helper == nil {
		return errors.New("ysf: helper not wired")
	}
	if !reflectorIDRegex.MatchString(id) {
		return ErrInvalidReflector
	}
	n, _ := strconv.ParseUint(id, 10, 32)
	_, err := m.helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonYsfgateway,
		Port:   m.remoteCommandPort(),
		Verb:   helperclient.VerbYsfLinkFcs(uint32(n)),
	})
	return err
}

// unlink issues the UnLink UDP verb via the helper.
func (m *manager) unlink(ctx context.Context) error {
	if m.helper == nil {
		return errors.New("ysf: helper not wired")
	}
	_, err := m.helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonYsfgateway,
		Port:   m.remoteCommandPort(),
		Verb:   helperclient.VerbYsfUnlink(),
	})
	return err
}

// enable clears the /etc/ysf_paused flag via ModeFlagSet, re-enabling YSF
// in MMDVMHost's next mode rotation.
func (m *manager) enable(ctx context.Context) error {
	if m.helper == nil {
		return errors.New("ysf: helper not wired")
	}
	_, err := m.helper.ModeFlagSet(ctx, helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewModePausedFlag(helperclient.ModeYsf),
		Value: false,
	})
	return err
}

// disable sets the /etc/ysf_paused flag, keeping MMDVMHost from switching
// into YSF until the operator re-enables it.
func (m *manager) disable(ctx context.Context) error {
	if m.helper == nil {
		return errors.New("ysf: helper not wired")
	}
	_, err := m.helper.ModeFlagSet(ctx, helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewModePausedFlag(helperclient.ModeYsf),
		Value: true,
	})
	return err
}

// ErrInvalidReflector is returned when a user-supplied reflector ID does
// not match the 5-digit numeric shape the Rust helper will accept.
var ErrInvalidReflector = errors.New("reflector id must be exactly 5 digits")

// errf wraps err with the given prefix while preserving errors.Is/As. Used
// by handlers to decorate helper failures without burying the cause.
func errf(prefix string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", prefix, err)
}
