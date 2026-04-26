// SystemInfo call. Mirrors helper/src/protocol.rs `SystemInfoResult` and
// helper/src/commands/system.rs. The command takes no arguments — the
// helper iterates its compile-time daemon allow-list and probes each
// binary's `--version` output in parallel, recording "unknown" for any
// probe that fails, times out, or emits unparseable output.
//
// Per-daemon probe failures are NOT errors — they live in the `versions`
// map as the literal string "unknown". The only errors surfaced here are
// transport-level (socket dead, helper not running, malformed envelope).

package helperclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// SystemInfoResult mirrors the Rust-side `SystemInfoResult`. Keys are the
// canonical daemon slugs (e.g. "mmdvmhost", "dmrgateway") and values are
// either a parsed version string or the literal "unknown".
type SystemInfoResult struct {
	Versions map[string]string `json:"versions"`
}

// SystemInfo issues a {"cmd":"system_info"} RPC. The helper probes every
// daemon in its compile-time allow-list and returns a fully-populated map;
// callers can display "unknown" entries as "not installed" without having
// to handle missing keys specially.
func (c *Client) SystemInfo(ctx context.Context) (*SystemInfoResult, error) {
	id := c.nextID.Add(1)
	req := request{Cmd: "system_info", ID: id}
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
		return nil, fmt.Errorf("helperclient: system_info failed: %s", msg)
	}
	if len(resp.Data) == 0 {
		return nil, errors.New("helperclient: system_info: empty result")
	}
	var out SystemInfoResult
	if err := json.Unmarshal(resp.Data, &out); err != nil {
		return nil, fmt.Errorf("helperclient: system_info decode: %w", err)
	}
	if out.Versions == nil {
		out.Versions = map[string]string{}
	}
	return &out, nil
}
