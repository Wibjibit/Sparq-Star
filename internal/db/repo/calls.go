// Package repo is the thin CRUD layer over the calls/heard tables.
//
// SQL lives inline in this file as unexported const strings rather than being
// split into internal/db/queries/*.sql + go:embed. Both approaches are listed
// as acceptable in the Phase 3 brief; inline keeps the statements right next
// to their callers, which is the smaller surface for v1. A stub of the sql
// file is kept under internal/db/queries/calls.sql so the embed split can be
// swapped in later without layout churn.
//
// Every method takes context.Context and operates on the DB wrapper from
// package internal/db, so transactions and read-only reads hit the correct
// pool handle automatically.
package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/db"
	"github.com/Wibjibit/Sparq-Star/internal/db/models"
)

// CallEvent is the start-of-call payload the MMDVMHost log parser emits. A
// compatible type is expected to live in internal/daemons/mmdvmhost; while
// Agent B's parser package is still being delivered, we keep the shape here
// so the DB layer can compile and round-trip tests independently. Once
// mmdvmhost.CallEvent lands, callers can pass either (field names match) and
// the orchestrator can collapse this to a re-export.
type CallEvent struct {
	Mode        string
	Slot        *int64
	SrcCallsign string
	SrcID       *int64
	DstTarget   *string
	Source      string
	Started     time.Time
	Alias       *string
}

// FinishMetrics are the end-of-call measurements produced by the parser when
// the terminator line arrives. Any field can be nil if the parser could not
// extract it (e.g. RSSI on network-sourced calls).
type FinishMetrics struct {
	BERPct  *float64
	LossPct *float64
	RSSIDbm *int64
}

// Repo bundles the prepared-statement-free query helpers. The zero value is
// not usable; construct with New.
type Repo struct {
	db *db.DB
}

// New wraps a DB handle. The returned Repo is safe for concurrent use — all
// serialisation is handled by the underlying sql.DB pools.
func New(d *db.DB) *Repo { return &Repo{db: d} }

const insertStartSQL = `
INSERT INTO calls (
    mode, slot, src_callsign, src_id, dst_target, source,
    started_at, alias
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
`

// InsertStart records the opening of a transmission and returns the new row
// ID so later FinishCall and UpsertHeard calls can reference it. The row's
// ended_at / duration_ms / rssi / ber / loss columns stay NULL until
// FinishCall lands.
func (r *Repo) InsertStart(ctx context.Context, ev CallEvent) (int64, error) {
	if ev.Mode == "" || ev.SrcCallsign == "" || ev.Source == "" {
		return 0, errors.New("repo: CallEvent missing required mode/src/source")
	}
	res, err := r.db.Writer.ExecContext(ctx, insertStartSQL,
		ev.Mode,
		nullableInt64(ev.Slot),
		ev.SrcCallsign,
		nullableInt64(ev.SrcID),
		nullableString(ev.DstTarget),
		ev.Source,
		db.ToUnixMs(ev.Started),
		nullableString(ev.Alias),
	)
	if err != nil {
		return 0, fmt.Errorf("insert call: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("insert call id: %w", err)
	}
	return id, nil
}

const finishCallSQL = `
UPDATE calls
   SET ended_at = ?,
       duration_ms = CAST(? - started_at AS INTEGER),
       ber_pct = ?,
       loss_pct = ?,
       rssi_dbm = ?
 WHERE id = ?
`

// FinishCall writes the call terminator data. endedMs is computed once at the
// repo layer so both `ended_at` and the derived `duration_ms` stay in lock
// step even if the caller's clock skews between start and finish.
func (r *Repo) FinishCall(ctx context.Context, id int64, ended time.Time, m FinishMetrics) error {
	endedMs := db.ToUnixMs(ended)
	res, err := r.db.Writer.ExecContext(ctx, finishCallSQL,
		endedMs,
		endedMs,
		nullableFloat64(m.BERPct),
		nullableFloat64(m.LossPct),
		nullableInt64(m.RSSIDbm),
		id,
	)
	if err != nil {
		return fmt.Errorf("finish call: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("finish call rows: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("repo: FinishCall: no call with id=%d", id)
	}
	return nil
}

const upsertHeardSQL = `
INSERT INTO heard (callsign, mode, last_heard_at, last_call_id, count)
VALUES (?, ?, ?, ?, 1)
ON CONFLICT(callsign, mode) DO UPDATE SET
    last_heard_at = excluded.last_heard_at,
    last_call_id  = excluded.last_call_id,
    count         = heard.count + 1
`

// UpsertHeard bumps the per-(callsign, mode) aggregate row. callID is the row
// returned by InsertStart for the call this event belongs to; pass 0 to store
// NULL (useful for backfill tests).
func (r *Repo) UpsertHeard(ctx context.Context, mode, callsign string, callID int64, ts time.Time) error {
	if mode == "" || callsign == "" {
		return errors.New("repo: UpsertHeard requires mode and callsign")
	}
	var cid any
	if callID > 0 {
		cid = callID
	} else {
		cid = nil
	}
	_, err := r.db.Writer.ExecContext(ctx, upsertHeardSQL,
		callsign, mode, db.ToUnixMs(ts), cid,
	)
	if err != nil {
		return fmt.Errorf("upsert heard: %w", err)
	}
	return nil
}

const recentCallsSQL = `
SELECT id, mode, slot, src_callsign, src_id, dst_target, source,
       rssi_dbm, ber_pct, loss_pct, started_at, ended_at, duration_ms, alias
  FROM calls
 ORDER BY started_at DESC
 LIMIT ?
`

// RecentCalls returns the newest `limit` calls in started_at-DESC order. It
// runs on the read-only pool so it will not queue behind an in-progress
// writer.
func (r *Repo) RecentCalls(ctx context.Context, limit int) ([]models.Call, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := r.db.Reader.QueryContext(ctx, recentCallsSQL, limit)
	if err != nil {
		return nil, fmt.Errorf("recent calls: %w", err)
	}
	defer rows.Close()

	out := make([]models.Call, 0, limit)
	for rows.Next() {
		var (
			c          models.Call
			slot       sql.NullInt64
			srcID      sql.NullInt64
			dst        sql.NullString
			rssi       sql.NullInt64
			ber        sql.NullFloat64
			loss       sql.NullFloat64
			startedMs  int64
			endedMs    sql.NullInt64
			durationMs sql.NullInt64
			alias      sql.NullString
		)
		if err := rows.Scan(
			&c.ID, &c.Mode, &slot, &c.SrcCallsign, &srcID, &dst, &c.Source,
			&rssi, &ber, &loss, &startedMs, &endedMs, &durationMs, &alias,
		); err != nil {
			return nil, fmt.Errorf("scan call: %w", err)
		}
		c.Slot = nullInt64ToPtr(slot)
		c.SrcID = nullInt64ToPtr(srcID)
		c.DstTarget = nullStringToPtr(dst)
		c.RSSIDbm = nullInt64ToPtr(rssi)
		c.BERPct = nullFloat64ToPtr(ber)
		c.LossPct = nullFloat64ToPtr(loss)
		c.Started = db.FromUnixMs(startedMs)
		if endedMs.Valid {
			t := db.FromUnixMs(endedMs.Int64)
			c.Ended = &t
		}
		c.DurationMs = nullInt64ToPtr(durationMs)
		c.Alias = nullStringToPtr(alias)
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iter calls: %w", err)
	}
	return out, nil
}

// --- null helpers ------------------------------------------------------------

func nullableInt64(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullableString(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullableFloat64(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullInt64ToPtr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	i := v.Int64
	return &i
}

func nullStringToPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func nullFloat64ToPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}
