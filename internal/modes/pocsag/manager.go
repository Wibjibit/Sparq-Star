// Package pocsag implements the POCSAG / DAPNET mode wiring for sparq-web.
//
// POCSAG is unusual among Sparq's modes: the DAPNETGateway daemon only
// receives pages pushed from the DAPNET network — there is no
// RemoteCommand socket, and no link / unlink verb exists. Only the
// enable / disable mode-pause flag applies.
//
// For this phase we parse every DAPNETGateway log line and publish it on
// /events/pocsag without splitting personal vs global. Upstream WPSD uses
// a <MY_RIC> sentinel inserted by the dashboard (not the daemon) to gate
// personal messages; that is captured as Q-18 in open-questions.md.
package pocsag

import (
	"context"
	"errors"
	"fmt"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
)

// modeSlug is the ModeSlug name used for `/etc/pocsag_paused`. POCSAG is
// not an MMDVMHost RemoteCommand mode, so it is absent from the core enum
// in internal/helperclient/remote_command.go; the canonical constant lives
// alongside the other slugs in internal/helperclient/mode_switch.go as
// ModePocsag, re-exported here as a package-local alias for readability.
const modeSlug = helperclient.ModePocsag

// Manager owns the POCSAG business logic: enable/disable via helper's
// ModeFlagSet and (future) any state the live events channel needs to
// surface. Kept small so unit tests can drive it with a fake helper.
type Manager struct {
	helper HelperClient
}

// HelperClient is the subset of helperclient.Client the manager needs.
// Keeping this as an interface lets pocsag_test.go drop in a fake.
type HelperClient interface {
	ModeFlagSet(ctx context.Context, args helperclient.ModeFlagSetArgs) (*helperclient.ModeFlagSetResult, error)
}

// NewManager constructs a Manager around a helper client. A nil helper is
// accepted (tests render-only paths), but calls to enable/disable will
// return an error.
func NewManager(helper HelperClient) *Manager {
	return &Manager{helper: helper}
}

// Enable clears the `/etc/pocsag_paused` flag, letting MMDVMHost honour
// POCSAG again. Idempotent — helper removes missing flag files cleanly.
func (m *Manager) Enable(ctx context.Context) error {
	return m.setPaused(ctx, false)
}

// Disable creates `/etc/pocsag_paused`, telling MMDVMHost to suppress the
// POCSAG mode. Idempotent.
func (m *Manager) Disable(ctx context.Context) error {
	return m.setPaused(ctx, true)
}

func (m *Manager) setPaused(ctx context.Context, paused bool) error {
	if m.helper == nil {
		return errors.New("pocsag: helper client is nil")
	}
	args := helperclient.ModeFlagSetArgs{
		Flag:  helperclient.NewModePausedFlag(modeSlug),
		Value: paused,
	}
	if _, err := m.helper.ModeFlagSet(ctx, args); err != nil {
		return fmt.Errorf("pocsag: mode_flag_set (paused=%v): %w", paused, err)
	}
	return nil
}
