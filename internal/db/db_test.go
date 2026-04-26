package db

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
)

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestOpenInMemoryAppliesPragmas(t *testing.T) {
	t.Parallel()

	d, err := Open(":memory:", quietLogger())
	if err != nil {
		t.Fatalf("Open(:memory:): %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	ctx := context.Background()

	cases := []struct {
		pragma string
		want   string
	}{
		{"journal_mode", "memory"}, // :memory: databases coerce WAL down to MEMORY
		{"synchronous", "1"},       // NORMAL == 1
		{"foreign_keys", "1"},
		{"busy_timeout", "5000"},
		{"temp_store", "2"}, // MEMORY == 2
	}

	for _, c := range cases {
		var got string
		if err := d.Writer.QueryRowContext(ctx, "PRAGMA "+c.pragma).Scan(&got); err != nil {
			t.Fatalf("read pragma %s: %v", c.pragma, err)
		}
		if got != c.want {
			t.Errorf("pragma %s = %q, want %q", c.pragma, got, c.want)
		}
	}
}

func TestOpenFileAppliesWAL(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "sparq.db")

	d, err := Open(path, quietLogger())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	var mode string
	if err := d.Writer.QueryRowContext(context.Background(), "PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Errorf("journal_mode = %q, want %q", mode, "wal")
	}
}

func TestCloseIdempotentOnNil(t *testing.T) {
	t.Parallel()
	var d *DB
	if err := d.Close(); err != nil {
		t.Fatalf("nil Close returned %v", err)
	}
}

func TestUnixMsRoundTrip(t *testing.T) {
	t.Parallel()
	now := NowUnixMs()
	got := ToUnixMs(FromUnixMs(now))
	if got != now {
		t.Errorf("ToUnixMs(FromUnixMs(%d)) = %d", now, got)
	}
}
