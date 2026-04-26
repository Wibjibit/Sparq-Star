package app

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sparq "github.com/Wibjibit/Sparq-Star"
	"github.com/Wibjibit/Sparq-Star/internal/daemons/mmdvmhost"
	"github.com/Wibjibit/Sparq-Star/internal/db"
	"github.com/Wibjibit/Sparq-Star/internal/db/repo"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// TestGoldenReplayDBRowParity feeds the full normal-day fixture directly into
// the parser -> pipeline.handle() path (no watcher) and asserts DB row counts
// match the golden tuple counts. The matrix brief calls for:
//   - COUNT(*) FROM calls == parsed tuple count (ended events)
//   - COUNT(DISTINCT callsign||mode) FROM heard == distinct end-callsigns
//
// We bypass the watcher by synthesising LineEvent values directly. That is
// the "direct parser" variant mentioned in the validation brief: it proves
// the parser->repo->hub chain is internally consistent without making the
// test sensitive to filesystem poll jitter.
func TestGoldenReplayDBRowParity(t *testing.T) {
	fixture := filepath.Join("..", "..", "test", "fixtures", "mmdvm-logs", "normal-day.log")
	golden := filepath.Join("..", "..", "test", "fixtures", "mmdvm-logs", "golden", "normal-day.json")

	// Figure out the expected row counts from the golden.
	raw, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	type tuple struct {
		Kind    string `json:"kind"`
		Mode    string `json:"mode"`
		SrcCall string `json:"src_callsign"`
	}
	var tuples []tuple
	if err := json.Unmarshal(raw, &tuples); err != nil {
		t.Fatalf("unmarshal golden: %v", err)
	}

	wantEnded := 0
	distinctHeard := map[string]struct{}{}
	for _, tp := range tuples {
		if tp.Kind == "ended" {
			wantEnded++
		}
		// heard aggregates by (callsign, mode) and is bumped on start; POCSAG
		// has no start tuple, but the pipeline synthesises one on its ended
		// event (see pipeline.handle), so distinct (callsign, mode) pairs
		// across BOTH started and ended events represent the heard population.
		if tp.SrcCall != "" {
			distinctHeard[tp.SrcCall+"|"+tp.Mode] = struct{}{}
		}
	}

	// Pipeline wiring.
	logDir := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "sparq.db")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	d, err := db.Open(dbPath, log)
	if err != nil {
		t.Fatalf("db open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := db.Migrate(context.Background(), d, sparq.MigrationsFS, "migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	calls := repo.New(d)
	hub := sse.NewHub(log)
	channel := hub.Channel("calls")

	watcher := mmdvmhost.NewWatcher(logDir, log, nil)
	parser := mmdvmhost.NewParser(log)
	pipeline := newCallPipeline(log, watcher, parser, calls, channel)

	// Read the fixture line-by-line and feed the parser directly. pipeline.handle
	// consumes the resulting CallEvent, runs the repo writes, and publishes SSE.
	f, err := os.Open(fixture)
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()

	ctx := context.Background()
	scanner := bufio.NewScanner(f)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, len(buf))

	fileDay := time.Date(2024, 5, 14, 0, 0, 0, 0, time.UTC)
	var byteOff int64
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		byteOff += int64(len(line)) + 1
		ev, ok := parser.Process(mmdvmhost.LineEvent{
			Line:       line,
			FileDay:    fileDay,
			ByteOffset: byteOff,
		})
		if !ok {
			continue
		}
		pipeline.handle(ctx, ev)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan fixture: %v", err)
	}

	// --- assertions
	var startedRows, endedRows, totalRows int
	if err := d.Reader.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM calls").Scan(&totalRows); err != nil {
		t.Fatalf("count calls: %v", err)
	}
	if err := d.Reader.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM calls WHERE ended_at IS NOT NULL").Scan(&endedRows); err != nil {
		t.Fatalf("count ended: %v", err)
	}
	if err := d.Reader.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM calls WHERE ended_at IS NULL").Scan(&startedRows); err != nil {
		t.Fatalf("count unstopped: %v", err)
	}

	if endedRows != wantEnded {
		t.Errorf("calls WHERE ended_at IS NOT NULL = %d, want %d (golden ended count)",
			endedRows, wantEnded)
	}
	// Every tuple either closes to a row, or is a started without a matching
	// end - the fixture has no dangling starts, so all rows should be closed.
	if startedRows != 0 {
		t.Errorf("calls WHERE ended_at IS NULL = %d, want 0 (no dangling starts)", startedRows)
	}
	if totalRows != wantEnded {
		t.Errorf("calls total rows = %d, want %d", totalRows, wantEnded)
	}

	var heardRows int
	if err := d.Reader.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM heard").Scan(&heardRows); err != nil {
		t.Fatalf("count heard: %v", err)
	}
	if heardRows != len(distinctHeard) {
		t.Errorf("heard rows = %d, want %d (distinct callsign|mode in golden)",
			heardRows, len(distinctHeard))
	}

	// Distinct-callsign-per-mode check on the SQL side too, for belt-and-braces.
	var heardDistinct int
	if err := d.Reader.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM (SELECT DISTINCT callsign, mode FROM heard)`,
	).Scan(&heardDistinct); err != nil {
		t.Fatalf("count heard distinct: %v", err)
	}
	if heardDistinct != len(distinctHeard) {
		t.Errorf("heard DISTINCT count = %d, want %d", heardDistinct, len(distinctHeard))
	}

	t.Logf("golden replay -> calls=%d (expected %d), heard=%d (expected %d)",
		totalRows, wantEnded, heardRows, len(distinctHeard))
}
