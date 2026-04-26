package helperclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// ModeFlagKind names the closed set of flag-file families the helper
// recognises. Mirrors the serde `tag = "kind"` discriminator on the Rust
// `ModeFlag` enum in helper/src/protocol.rs.
type ModeFlagKind string

const (
	// FlagDmrNetDisabled marks `/etc/.dmr-<netId>_disabled`. Arg is the DMR
	// network identifier (BM, TGIF, FreeDMR, XLX, DMR+, etc.).
	FlagDmrNetDisabled ModeFlagKind = "dmr_net_disabled"
	// FlagDstarRadioMmdvmhost marks `/etc/dstar-radio.mmdvmhost`. No arg.
	FlagDstarRadioMmdvmhost ModeFlagKind = "dstar_radio_mmdvmhost"
	// FlagModePaused marks `/etc/<mode>_paused`. Arg is a ModeSlug.
	FlagModePaused ModeFlagKind = "mode_paused"
)

// ModeFlag is the tagged-union payload that names a specific flag file.
// Construct via NewDmrNetDisabledFlag / NewModePausedFlag / the
// FlagDstarRadioMmdvmhost constant so the serialized shape matches the
// Rust `#[serde(tag = "kind", content = "arg")]` expectation.
type ModeFlag struct {
	Kind ModeFlagKind `json:"kind"`
	Arg  any          `json:"arg,omitempty"`
}

// NewDmrNetDisabledFlag builds a ModeFlag targeting
// `/etc/.dmr-<netId>_disabled`. The netId is passed to the helper verbatim
// — the Rust side re-validates it against the same [A-Za-z0-9_+] charset.
func NewDmrNetDisabledFlag(netID string) ModeFlag {
	return ModeFlag{Kind: FlagDmrNetDisabled, Arg: netID}
}

// NewModePausedFlag builds a ModeFlag targeting `/etc/<mode>_paused`.
func NewModePausedFlag(mode ModeSlug) ModeFlag {
	return ModeFlag{Kind: FlagModePaused, Arg: mode}
}

// NewDstarRadioMmdvmhostFlag builds a ModeFlag targeting
// `/etc/dstar-radio.mmdvmhost`.
func NewDstarRadioMmdvmhostFlag() ModeFlag {
	return ModeFlag{Kind: FlagDstarRadioMmdvmhost}
}

// ModeFlagSetArgs is the typed payload for the helper's ModeFlagSet command.
// Mirrors helper/src/protocol.rs `ModeFlagSetArgs`. Value=true creates the
// flag file; Value=false removes it idempotently.
type ModeFlagSetArgs struct {
	Flag  ModeFlag `json:"flag"`
	Value bool     `json:"value"`
}

// ModeFlagSetResult is the helper's reply payload for a successful
// ModeFlagSet.
type ModeFlagSetResult struct {
	Path    string `json:"path"`
	Present bool   `json:"present"`
}

// ModeFlagSet creates or removes a mode-enablement flag file atomically.
// The flag name is constrained by the closed ModeFlagKind enum on the Rust
// side, so callers cannot ask the helper to touch an arbitrary path.
func (c *Client) ModeFlagSet(ctx context.Context, args ModeFlagSetArgs) (*ModeFlagSetResult, error) {
	id := c.nextID.Add(1)
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("helperclient: marshal mode_flag_set args: %w", err)
	}
	req := request{Cmd: "mode_flag_set", ID: id, Args: rawArgs}
	resp, err := c.call(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.ID != id {
		return nil, fmt.Errorf("helperclient: id mismatch: sent %d got %d", id, resp.ID)
	}
	if !resp.OK {
		msg := resp.Error
		if msg == "" {
			msg = "(no error message)"
		}
		return nil, fmt.Errorf("helperclient: mode_flag_set failed: %s", msg)
	}
	if len(resp.Data) == 0 {
		return nil, errors.New("helperclient: mode_flag_set: empty result")
	}
	var out ModeFlagSetResult
	if err := json.Unmarshal(resp.Data, &out); err != nil {
		return nil, fmt.Errorf("helperclient: mode_flag_set decode: %w", err)
	}
	return &out, nil
}
