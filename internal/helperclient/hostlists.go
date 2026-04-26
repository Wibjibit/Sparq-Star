// Hostlists refresh call. Mirrors helper/src/protocol.rs
// `HostlistsRefresh{id, args}` and helper/src/commands/hostlists.rs.
//
// The helper-side command fetches `wpsd-hostfiles.tar.bz2` +
// `hostfile-checksums` from the single allow-listed upstream
// (`UpstreamURL`), verifies every entry's SHA-256, extracts the chosen
// files, atomic-swaps them into `/usr/local/etc/`, and merges any
// operator overrides from `/etc/sparq/host-overrides/<name>.txt`. The
// web layer only selects a subset and/or forces; it never controls the
// URL.

package helperclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// UpstreamURL is the single allow-listed origin for the hostfile bundle.
// Mirrors helper/src/commands/hostlists.rs::UPSTREAM_URL. The Rust side
// is the enforcement point; this constant is kept here only so the Go
// layer can surface the origin in UI and audit records.
const UpstreamURL = "https://hostfiles.w0chp.net"

// CanonicalHostFiles lists every filename the refresh pipeline is
// allowed to install. Order matches the HostFileName enum in
// helper/src/protocol.rs.
var CanonicalHostFiles = []string{
	"APRSHosts.txt",
	"aprs_servers.json",
	"DMR_Hosts.txt",
	"DPlus_Hosts.txt",
	"XLXHosts.txt",
	"CCS_Hosts.txt",
	"DCS_Hosts.txt",
	"DExtra_Hosts.txt",
	"YSFHosts.txt",
	"P25Hosts.txt",
	"NXDNHosts.txt",
	"DMRIds.dat",
	"user.csv",
	"BM_TGs.json",
	"groups.txt",
}

// IsCanonicalHostFile reports whether name is in the allow-list.
func IsCanonicalHostFile(name string) bool {
	for _, n := range CanonicalHostFiles {
		if n == name {
			return true
		}
	}
	return false
}

// HostlistsRefreshArgs mirrors the Rust-side `HostlistsRefreshArgs`.
// Force bypasses the 4h cadence floor; Files=nil means "refresh all
// canonical entries". Any string in Files must be one of
// CanonicalHostFiles or the helper rejects the whole request.
type HostlistsRefreshArgs struct {
	Force bool     `json:"force,omitempty"`
	Files []string `json:"files,omitempty"`
}

// HostlistsRefreshResult mirrors the Rust-side
// `HostlistsRefreshResult`.
type HostlistsRefreshResult struct {
	JobID           string   `json:"job_id"`
	FilesUpdated    []string `json:"files_updated"`
	BytesDownloaded uint64   `json:"bytes_downloaded"`
	SHA256Verified  bool     `json:"sha256_verified"`
	DurationMs      int64    `json:"duration_ms"`
}

// HostlistsRefresh issues a {"cmd":"hostlists_refresh"} RPC. The helper
// performs the entire fetch+verify+extract+merge pipeline and returns a
// structured result. Any single SHA-256 mismatch aborts the whole run
// (no partial writes); on the happy path, every file in args.Files has
// been verified and atomically swapped into place by the time this
// returns.
func (c *Client) HostlistsRefresh(ctx context.Context, args HostlistsRefreshArgs) (*HostlistsRefreshResult, error) {
	for _, f := range args.Files {
		if !IsCanonicalHostFile(f) {
			return nil, fmt.Errorf("helperclient: hostlists: %q not in allow-list", f)
		}
	}
	id := c.nextID.Add(1)
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("helperclient: marshal args: %w", err)
	}
	req := request{Cmd: "hostlists_refresh", ID: id, Args: rawArgs}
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
		return nil, fmt.Errorf("helperclient: hostlists_refresh failed: %s", msg)
	}
	var out HostlistsRefreshResult
	if len(resp.Data) == 0 {
		return nil, errors.New("helperclient: hostlists_refresh: empty result")
	}
	if err := json.Unmarshal(resp.Data, &out); err != nil {
		return nil, fmt.Errorf("helperclient: hostlists_refresh decode: %w", err)
	}
	return &out, nil
}
