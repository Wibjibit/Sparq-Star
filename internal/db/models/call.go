// Package models holds the Go struct mirrors of persisted rows.
//
// Nullable columns are represented with pointer types (e.g. *int64, *string)
// rather than a mix of sql.NullXxx wrappers. One convention across the
// package is easier to reason about, JSON-encodes cleanly (nil -> null), and
// lets callers use ordinary Go equality when comparing zero-valued optional
// fields.
//
// Timestamps are exposed as time.Time; conversion to/from the INTEGER unix
// millisecond columns happens only in the repo layer.
package models

import "time"

// Call mirrors one row of the `calls` table. A call is "in flight" while
// Ended is nil; DurationMs is populated when Ended lands.
type Call struct {
	ID          int64
	Mode        string
	Slot        *int64
	SrcCallsign string
	SrcID       *int64
	DstTarget   *string
	Source      string // "rf" | "net"
	RSSIDbm     *int64
	BERPct      *float64
	LossPct     *float64
	Started     time.Time
	Ended       *time.Time
	DurationMs  *int64
	Alias       *string
}

// InFlight reports whether the call has not yet ended.
func (c Call) InFlight() bool { return c.Ended == nil }

// Heard mirrors one row of the `heard` table. Count is the cumulative number
// of transmissions we've logged for (Callsign, Mode) over the retention
// window.
type Heard struct {
	Callsign    string
	Mode        string
	LastHeardAt time.Time
	LastCallID  *int64
	Count       int64
}
