package handlers

// system_deps.go binds Agent A's sysinfo.Reader and Agent C's
// helperclient.Client to the narrow interfaces the /api/v1/system/info
// and /events/system handlers consume. The interfaces exist so tests
// can swap in fakes without standing up /proc fixtures or a live
// helper socket — production wiring passes in the real concrete types.

import (
	"context"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/sysinfo"
)

// SysinfoReader is the slice of *sysinfo.Reader the web layer consumes.
// Agent A's Reader.Snapshot is context-accepting but never returns an
// error (it degrades missing fields to their zero value), so this
// interface mirrors that no-error signature verbatim.
type SysinfoReader interface {
	Snapshot(ctx context.Context) sysinfo.Snapshot
}

// SystemInfoFetcher is the slice of *helperclient.Client the web layer
// consumes for the slow-lane version probe. On helper-down the call
// returns an error and callers treat it as "versions unavailable" —
// they do not 500.
type SystemInfoFetcher interface {
	SystemInfo(ctx context.Context) (*helperclient.SystemInfoResult, error)
}
