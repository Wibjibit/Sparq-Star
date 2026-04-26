package helperclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// ModePocsag is the ModeSlug token for POCSAG paging. The core ModeSlug
// enum in remote_command.go covers the voice modes MMDVMHost can toggle
// via its UDP remote-command port; POCSAG is driven by DAPNETGateway and
// does not appear in the RC verb's mode set, but it is a valid mode for
// the pause-flag and INI-toggle paths, so we pin the slug here as a peer
// constant rather than letting per-mode packages redeclare it locally.
const ModePocsag ModeSlug = "pocsag"

// ModeSwitchArgs is the typed payload for the helper's ModeSwitch command.
// Mirrors helper/src/protocol.rs `ModeSwitchArgs`.
//
// MmdvmhostPort must be the live value read from the daemon's INI
// (`/etc/mmdvmhost [Remote Control] Port`). Address is optional and only
// set by tests.
type ModeSwitchArgs struct {
	Mode          ModeSlug `json:"mode"`
	MmdvmhostPort uint16   `json:"mmdvmhost_port"`
	Address       string   `json:"address,omitempty"`
}

// ModeSwitchResult is the helper's reply payload for a successful ModeSwitch.
type ModeSwitchResult struct {
	SwitchedTo string `json:"switched_to"`
}

// ModeSwitch asks MMDVMHost to switch into the given mode via its
// RemoteCommand UDP port. ModeSwitch does **not** restart daemons; INI
// `[<mode>] Enable=` toggles and the matching restart cascade are the
// responsibility of a paired ConfigWrite call.
func (c *Client) ModeSwitch(ctx context.Context, args ModeSwitchArgs) (*ModeSwitchResult, error) {
	id := c.nextID.Add(1)
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("helperclient: marshal mode_switch args: %w", err)
	}
	req := request{Cmd: "mode_switch", ID: id, Args: rawArgs}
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
		return nil, fmt.Errorf("helperclient: mode_switch failed: %s", msg)
	}
	if len(resp.Data) == 0 {
		return nil, errors.New("helperclient: mode_switch: empty result")
	}
	var out ModeSwitchResult
	if err := json.Unmarshal(resp.Data, &out); err != nil {
		return nil, fmt.Errorf("helperclient: mode_switch decode: %w", err)
	}
	return &out, nil
}
