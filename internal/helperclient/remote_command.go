package helperclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// DaemonSlug names a G4KLX daemon that exposes a RemoteCommand UDP socket.
// Mirrors the Rust `DaemonSlug` enum in helper/src/protocol.rs.
type DaemonSlug string

const (
	DaemonMmdvmhost   DaemonSlug = "mmdvmhost"
	DaemonDmrgateway  DaemonSlug = "dmrgateway"
	DaemonYsfgateway  DaemonSlug = "ysfgateway"
	DaemonP25gateway  DaemonSlug = "p25gateway"
	DaemonNxdngateway DaemonSlug = "nxdngateway"
	DaemonM17gateway  DaemonSlug = "m17gateway"
)

// ModeSlug is the on-wire name for an MMDVMHost mode. Matches the tokens
// accepted by MMDVMHost's `mode <slug>` RemoteCommand verb (see
// `wpsd-mmdvmremote` in legacy WPSD for the source-of-truth spellings).
type ModeSlug string

const (
	ModeIdle    ModeSlug = "idle"
	ModeLockout ModeSlug = "lockout"
	ModeDStar   ModeSlug = "d_star"
	ModeDmr     ModeSlug = "dmr"
	ModeYsf     ModeSlug = "ysf"
	ModeP25     ModeSlug = "p25"
	ModeNxdn    ModeSlug = "nxdn"
	ModeM17     ModeSlug = "m17"
)

// RcVerb is the tagged union of verbs the helper speaks over RemoteCommand
// UDP. Construct via one of the Verb* constructors below so the JSON shape
// matches the Rust `#[serde(tag = "op", content = "arg")]` expectation.
type RcVerb struct {
	Op  string `json:"op"`
	Arg any    `json:"arg,omitempty"`
}

// Verb constructors.

func VerbMmdvmMode(mode ModeSlug) RcVerb { return RcVerb{Op: "mmdvm_mode", Arg: mode} }
func VerbMmdvmStatus() RcVerb            { return RcVerb{Op: "mmdvm_status"} }
func VerbMmdvmHosts() RcVerb             { return RcVerb{Op: "mmdvm_hosts"} }
func VerbDmrStatus() RcVerb              { return RcVerb{Op: "dmr_status"} }
func VerbDmrHosts() RcVerb               { return RcVerb{Op: "dmr_hosts"} }
func VerbDmrEnable(netID string) RcVerb  { return RcVerb{Op: "dmr_enable", Arg: netID} }
func VerbDmrDisable(netID string) RcVerb { return RcVerb{Op: "dmr_disable", Arg: netID} }
func VerbYsfLinkYsf(id uint32) RcVerb    { return RcVerb{Op: "ysf_link_ysf", Arg: id} }
func VerbYsfLinkFcs(id uint32) RcVerb    { return RcVerb{Op: "ysf_link_fcs", Arg: id} }
func VerbYsfUnlink() RcVerb              { return RcVerb{Op: "ysf_unlink"} }
func VerbP25TalkGroup(tg uint32) RcVerb  { return RcVerb{Op: "p25_talk_group", Arg: tg} }
func VerbP25Unlink() RcVerb              { return RcVerb{Op: "p25_unlink"} }
func VerbNxdnTalkGroup(tg uint32) RcVerb { return RcVerb{Op: "nxdn_talk_group", Arg: tg} }
func VerbNxdnUnlink() RcVerb             { return RcVerb{Op: "nxdn_unlink"} }
func VerbM17Link(target string) RcVerb   { return RcVerb{Op: "m17_link", Arg: target} }
func VerbM17Unlink() RcVerb              { return RcVerb{Op: "m17_unlink"} }

// RcArgs is the typed payload for ModemRemoteCommand.
type RcArgs struct {
	Daemon  DaemonSlug `json:"daemon"`
	Port    uint16     `json:"port"`
	Verb    RcVerb     `json:"verb"`
	Address string     `json:"address,omitempty"`
}

// RcResult is the helper's reply payload for successful RemoteCommand calls.
type RcResult struct {
	Sent     bool   `json:"sent"`
	ReplyRaw string `json:"reply_raw,omitempty"`
}

// ModemRemoteCommand issues a {"cmd":"modem_remote_command"} call.
//
// The helper validates verb/daemon pairing, TG ranges, and UDP send semantics;
// callers must supply the UDP Port read from the daemon's INI (e.g.
// `/etc/ysfgateway [Remote Commands] Port`).
func (c *Client) ModemRemoteCommand(ctx context.Context, args RcArgs) (*RcResult, error) {
	id := c.nextID.Add(1)
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("helperclient: marshal rc args: %w", err)
	}
	req := request{Cmd: "modem_remote_command", ID: id, Args: rawArgs}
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
		return nil, fmt.Errorf("helperclient: modem_remote_command failed: %s", msg)
	}
	if len(resp.Data) == 0 {
		return nil, errors.New("helperclient: modem_remote_command: empty result")
	}
	var out RcResult
	if err := json.Unmarshal(resp.Data, &out); err != nil {
		return nil, fmt.Errorf("helperclient: modem_remote_command decode: %w", err)
	}
	return &out, nil
}
