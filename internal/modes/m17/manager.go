package m17

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/parseini"
)

// m17TargetRe mirrors the regex Agent A specified for the M17Target newtype
// on the Rust side: reflector names / designators are [A-Za-z0-9_-]{1,32}.
var m17TargetRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// modeFlagSlug is the on-wire name used by FlagModePaused for M17. Matches
// helperclient.ModeM17 / the `/etc/m17_paused` filename convention.
const modeFlagSlug = helperclient.ModeM17

// logFilenamePattern is the filename pattern for M17Gateway daily logs.
// WPSD's log-rotation list may not include M17Gateway, so this file may not
// exist in practice; the SSE tailer handles absence gracefully.
const logFilenamePattern = "M17Gateway-2006-01-02.log"

// iniDaemonKey is the key used with deps.INISource.Read(...) to fetch the
// on-disk /etc/m17gateway INI. Matches the schema descriptor's Name.
const iniDaemonKey = "m17gateway"

// manager owns the M17 mode state. It is cheap to construct and safe for
// concurrent handler invocation — every method is stateless beyond deps.
type manager struct {
	deps modes.Deps
}

func newManager(deps modes.Deps) *manager { return &manager{deps: deps} }

// resolvePort reads /etc/m17gateway [Remote Commands] Port via INISource.
// Returns a wrapped error when the INI is missing, unparseable, or does not
// declare a valid port. Handlers surface these as HTTP 503 so the UI can
// direct the operator to the config editor at /config/m17gateway.
func (m *manager) resolvePort() (uint16, error) {
	if m.deps.INISource == nil {
		return 0, errors.New("m17gateway INI source unavailable")
	}
	raw, err := m.deps.INISource.Read(iniDaemonKey)
	if err != nil {
		return 0, fmt.Errorf("read m17gateway ini: %w", err)
	}
	doc, err := parseini.Decode(raw)
	if err != nil {
		return 0, fmt.Errorf("decode m17gateway ini: %w", err)
	}
	v, ok := doc.Get("Remote Commands", "Port")
	if !ok {
		v, ok = doc.Get("RemoteCommand", "Port")
	}
	if !ok {
		return 0, errors.New("m17gateway: [Remote Commands] Port not set")
	}
	n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 16)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("m17gateway: invalid port %q", v)
	}
	return uint16(n), nil
}

// validateTarget enforces the M17Target regex at the handler boundary. The
// helper side re-validates on receipt; duplicating the check here lets us
// return a cleaner 400 without a round trip.
func validateTarget(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("target is required")
	}
	if !m17TargetRe.MatchString(s) {
		return "", errors.New("target must match [A-Za-z0-9_-]{1,32}")
	}
	return s, nil
}

// PROVISIONAL: the M17Gateway RemoteCommand wire strings (`Link <target>` and
// `UnLink`) are inferred from the sibling M17Gateway verbs and the legacy
// WPSD command surface. This has NOT been confirmed against a live
// M17Gateway build. Before GA, cross-check against the M17Gateway source
// (RemoteControl.cpp in upstream g4klx/M17Gateway) and adjust the verb
// constructors in internal/helperclient/remote_command.go if they differ.
// See Plans/open-questions.md entry for M17 RemoteCommand strings.

// callLink sends VerbM17Link(target) to the helper's modem_remote_command.
// Port is resolved first so missing config surfaces as a classified 503
// rather than being masked by a generic helper-unavailable message.
func (m *manager) callLink(ctx context.Context, target string) error {
	port, err := m.resolvePort()
	if err != nil {
		return err
	}
	if m.deps.Helper == nil {
		return errors.New("helper unavailable")
	}
	_, err = m.deps.Helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonM17gateway,
		Port:   port,
		Verb:   helperclient.VerbM17Link(target),
	})
	return err
}

// callUnlink sends VerbM17Unlink to the helper's modem_remote_command.
func (m *manager) callUnlink(ctx context.Context) error {
	port, err := m.resolvePort()
	if err != nil {
		return err
	}
	if m.deps.Helper == nil {
		return errors.New("helper unavailable")
	}
	_, err = m.deps.Helper.ModemRemoteCommand(ctx, helperclient.RcArgs{
		Daemon: helperclient.DaemonM17gateway,
		Port:   port,
		Verb:   helperclient.VerbM17Unlink(),
	})
	return err
}

// callSetPaused wraps ModeFlagSet with the FlagModePaused kind for m17.
// value=true creates /etc/m17_paused (disabling M17); value=false removes it.
func (m *manager) callSetPaused(ctx context.Context, paused bool) error {
	if m.deps.Helper == nil {
		return errors.New("helper unavailable")
	}
	_, err := m.deps.Helper.ModeFlagSet(ctx, helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewModePausedFlag(modeFlagSlug),
		Value: paused,
	})
	return err
}
