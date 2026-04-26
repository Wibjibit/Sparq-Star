// Package dstar hosts the D-Star mode manager: enable/disable, reflector
// picker backing data, and live link-state tracking from the ircddbgateway
// daemon log.
//
// SCOPE REDUCTION (Phase 5): Link and unlink actions are deferred to Phase
// 5.1. Agent A shipped helper/src/commands/dstar_remote.rs as an argv-validated
// exec shim around /usr/local/bin/remotecontrold, but the TCP framing the
// ircddbgateway `remotecontrold` protocol uses has not yet been
// reverse-engineered (OpenDV source-dive deferred). Until that's done, the
// helper does NOT expose the dstar_remote command on the UDS enum, so
// Link/Unlink from Go is not callable. `POST /api/v1/modes/dstar/{link,unlink}`
// therefore returns 501 Not Implemented with an explanatory JSON error body
// (see handlers.go). The exported sentinel ErrDeferred is returned by
// Manager.Link and Manager.Unlink so callers (tests, future 5.1 work) can
// identify the deferred path by errors.Is.
package dstar

import (
	"context"
	"errors"
	"sync"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
)

// ErrDeferred is returned by Manager.Link and Manager.Unlink for the entirety
// of Phase 5. Phase 5.1 will replace these stubs with a helper RPC once
// the ircddbgateway remotecontrold framing is documented.
var ErrDeferred = errors.New("dstar: link/unlink deferred pending ircddbgateway remotecontrold framing")

// LinkState is a snapshot of D-Star link/routing state tailed out of
// ircddbgateway's log. Each active repeater band produces at most one row;
// callers render them in the reflector panel on /modes/dstar.
type LinkState struct {
	Rptr     string `json:"rptr"`
	Refl     string `json:"refl"`
	Protocol string `json:"protocol"`
	Type     string `json:"type"`
	Dir      string `json:"dir"`
	AtUnix   int64  `json:"at_unix"`
}

// helperFlagSetter is the tiny subset of *helperclient.Client the manager
// relies on. Split out so unit tests can inject a fake without standing
// up a real UDS.
type helperFlagSetter interface {
	ModeFlagSet(ctx context.Context, args helperclient.ModeFlagSetArgs) (*helperclient.ModeFlagSetResult, error)
}

// Manager owns per-process D-Star state. Safe for concurrent use.
type Manager struct {
	helper helperFlagSetter

	mu    sync.RWMutex
	links map[string]LinkState // key = Rptr
}

// NewManager builds a Manager. helper may be nil in tests that only
// exercise link-state tracking and don't call Enable/Disable.
func NewManager(helper helperFlagSetter) *Manager {
	return &Manager{
		helper: helper,
		links:  map[string]LinkState{},
	}
}

// Enable removes the /etc/dstar-radio.mmdvmhost flag file (present = disabled
// in WPSD convention — the flag indicates "dstar radio is forced off under
// mmdvmhost"). Value=false clears the flag.
func (m *Manager) Enable(ctx context.Context) error {
	return m.setFlag(ctx, false)
}

// Disable creates the flag file.
func (m *Manager) Disable(ctx context.Context) error {
	return m.setFlag(ctx, true)
}

func (m *Manager) setFlag(ctx context.Context, disabled bool) error {
	if m.helper == nil {
		return errors.New("dstar: helper not wired")
	}
	_, err := m.helper.ModeFlagSet(ctx, helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewDstarRadioMmdvmhostFlag(),
		Value: disabled,
	})
	return err
}

// Link always returns ErrDeferred in Phase 5. Kept on the struct so the
// HTTP handler can call m.Link and uniformly emit the deferred 501 without
// special-casing nil method pointers.
func (m *Manager) Link(_ context.Context, _, _ string) error { return ErrDeferred }

// Unlink always returns ErrDeferred in Phase 5.
func (m *Manager) Unlink(_ context.Context, _ string) error { return ErrDeferred }

// UpdateLink records a new link-state entry keyed on Rptr. Returns the
// previous entry (if any) so the caller can decide whether to publish an
// SSE transition frame.
func (m *Manager) UpdateLink(s LinkState) (prev LinkState, changed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	was, had := m.links[s.Rptr]
	m.links[s.Rptr] = s
	if !had {
		return LinkState{}, true
	}
	if was == s {
		return was, false
	}
	return was, true
}

// ClearLink removes a repeater's link entry (used when an unlink event is
// parsed out of the log).
func (m *Manager) ClearLink(rptr string) (prev LinkState, had bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	was, ok := m.links[rptr]
	if ok {
		delete(m.links, rptr)
	}
	return was, ok
}

// Snapshot returns a copy of every tracked link state.
func (m *Manager) Snapshot() []LinkState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]LinkState, 0, len(m.links))
	for _, v := range m.links {
		out = append(out, v)
	}
	return out
}
