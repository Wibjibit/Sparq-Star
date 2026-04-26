package repo

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/db"
)

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// newTestDB stands up an in-memory SQLite with the real migration set applied
// so repo round-trips exercise the exact schema the runtime binary uses.
func newTestDB(t *testing.T) *db.DB {
	t.Helper()

	d, err := db.Open(":memory:", quietLogger())
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("abs module root: %v", err)
	}
	if err := db.Migrate(context.Background(), d, os.DirFS(root), "migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d
}

func ptrInt64(v int64) *int64     { return &v }
func ptrStr(s string) *string     { return &s }
func ptrFloat(f float64) *float64 { return &f }

func TestInsertStartAndRecent(t *testing.T) {
	t.Parallel()
	r := New(newTestDB(t))
	ctx := context.Background()

	start := time.Now().UTC().Truncate(time.Millisecond)

	id, err := r.InsertStart(ctx, CallEvent{
		Mode:        "DMR",
		Slot:        ptrInt64(2),
		SrcCallsign: "W1ABC",
		SrcID:       ptrInt64(1234567),
		DstTarget:   ptrStr("3100"),
		Source:      "rf",
		Started:     start,
		Alias:       ptrStr("Alice"),
	})
	if err != nil {
		t.Fatalf("InsertStart: %v", err)
	}
	if id <= 0 {
		t.Fatalf("InsertStart returned id %d", id)
	}

	recent, err := r.RecentCalls(ctx, 10)
	if err != nil {
		t.Fatalf("RecentCalls: %v", err)
	}
	if len(recent) != 1 {
		t.Fatalf("len(recent) = %d, want 1", len(recent))
	}
	c := recent[0]
	if c.ID != id || c.Mode != "DMR" || c.SrcCallsign != "W1ABC" || c.Source != "rf" {
		t.Errorf("recent[0] = %+v", c)
	}
	if c.Slot == nil || *c.Slot != 2 {
		t.Errorf("slot = %v, want 2", c.Slot)
	}
	if !c.InFlight() {
		t.Error("expected InFlight() true before FinishCall")
	}
	if !c.Started.Equal(start) {
		t.Errorf("started = %v, want %v", c.Started, start)
	}
}

func TestFinishCallPopulatesDuration(t *testing.T) {
	t.Parallel()
	r := New(newTestDB(t))
	ctx := context.Background()

	start := time.Now().UTC().Truncate(time.Millisecond)
	id, err := r.InsertStart(ctx, CallEvent{
		Mode:        "YSF",
		SrcCallsign: "G4XYZ",
		Source:      "net",
		Started:     start,
	})
	if err != nil {
		t.Fatalf("InsertStart: %v", err)
	}

	ended := start.Add(2500 * time.Millisecond)
	if err := r.FinishCall(ctx, id, ended, FinishMetrics{
		BERPct:  ptrFloat(0.4),
		LossPct: ptrFloat(0.0),
		RSSIDbm: ptrInt64(-70),
	}); err != nil {
		t.Fatalf("FinishCall: %v", err)
	}

	recent, err := r.RecentCalls(ctx, 1)
	if err != nil {
		t.Fatalf("RecentCalls: %v", err)
	}
	c := recent[0]
	if c.Ended == nil || !c.Ended.Equal(ended) {
		t.Errorf("ended = %v, want %v", c.Ended, ended)
	}
	if c.DurationMs == nil || *c.DurationMs != 2500 {
		t.Errorf("duration_ms = %v, want 2500", c.DurationMs)
	}
	if c.BERPct == nil || *c.BERPct != 0.4 {
		t.Errorf("ber_pct = %v, want 0.4", c.BERPct)
	}
	if c.RSSIDbm == nil || *c.RSSIDbm != -70 {
		t.Errorf("rssi_dbm = %v, want -70", c.RSSIDbm)
	}
}

func TestFinishCallMissingID(t *testing.T) {
	t.Parallel()
	r := New(newTestDB(t))
	err := r.FinishCall(context.Background(), 9999, time.Now(), FinishMetrics{})
	if err == nil {
		t.Fatal("expected error for missing id")
	}
}

func TestRecentCallsOrderedNewestFirst(t *testing.T) {
	t.Parallel()
	r := New(newTestDB(t))
	ctx := context.Background()

	base := time.Now().UTC().Truncate(time.Millisecond)
	for i, cs := range []string{"W1AAA", "W1BBB", "W1CCC"} {
		if _, err := r.InsertStart(ctx, CallEvent{
			Mode:        "DMR",
			SrcCallsign: cs,
			Source:      "rf",
			Started:     base.Add(time.Duration(i) * time.Second),
		}); err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
	}

	got, err := r.RecentCalls(ctx, 10)
	if err != nil {
		t.Fatalf("RecentCalls: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	want := []string{"W1CCC", "W1BBB", "W1AAA"}
	for i, c := range got {
		if c.SrcCallsign != want[i] {
			t.Errorf("recent[%d] = %s, want %s", i, c.SrcCallsign, want[i])
		}
	}
}

func TestUpsertHeardIncrementsCount(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	r := New(d)
	ctx := context.Background()

	now := time.Now().UTC().Truncate(time.Millisecond)
	// Seed real call rows so the heard.last_call_id FK is satisfied.
	ids := make([]int64, 3)
	for i := 0; i < 3; i++ {
		id, err := r.InsertStart(ctx, CallEvent{
			Mode:        "DMR",
			SrcCallsign: "W1ABC",
			Source:      "rf",
			Started:     now.Add(time.Duration(i) * time.Second),
		})
		if err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
		ids[i] = id
	}
	for i := 0; i < 3; i++ {
		if err := r.UpsertHeard(ctx, "DMR", "W1ABC", ids[i], now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("upsert %d: %v", i, err)
		}
	}

	var count int64
	var lastHeard int64
	err := d.Reader.QueryRowContext(ctx,
		`SELECT count, last_heard_at FROM heard WHERE callsign=? AND mode=?`,
		"W1ABC", "DMR",
	).Scan(&count, &lastHeard)
	if err != nil {
		t.Fatalf("select heard: %v", err)
	}
	if count != 3 {
		t.Errorf("count = %d, want 3", count)
	}
	wantLast := db.ToUnixMs(now.Add(2 * time.Second))
	if lastHeard != wantLast {
		t.Errorf("last_heard_at = %d, want %d", lastHeard, wantLast)
	}
}

func TestUpsertHeardSeparatesByMode(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	r := New(d)
	ctx := context.Background()
	ts := time.Now().UTC()

	if err := r.UpsertHeard(ctx, "DMR", "W1ABC", 0, ts); err != nil {
		t.Fatalf("dmr: %v", err)
	}
	if err := r.UpsertHeard(ctx, "YSF", "W1ABC", 0, ts); err != nil {
		t.Fatalf("ysf: %v", err)
	}

	var n int
	if err := d.Reader.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM heard WHERE callsign=?`, "W1ABC",
	).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 2 {
		t.Errorf("distinct heard rows = %d, want 2", n)
	}
}
