package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	sparq "github.com/Wibjibit/Sparq-Star"
	"github.com/Wibjibit/Sparq-Star/internal/daemons/mmdvmhost"
	"github.com/Wibjibit/Sparq-Star/internal/db"
	"github.com/Wibjibit/Sparq-Star/internal/db/repo"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// TestLatencyP95Under500ms feeds 100 MMDVM lines (50 start/end pairs) through
// the full pipeline against a temp log dir and SQLite file, and measures the
// wall-clock lag between `t_write` (when the test appended the log line) and
// `t_recv` (when the SSE client received the resulting frame). The brief
// calls for p95 < 500 ms; we report min/p50/p95/max so a regression is easy
// to spot.
//
// On Windows the watcher's fsnotify backend coalesces WRITE events and falls
// back to a 250 ms poll; that sets the floor for our measurements. A single
// 100-line run produced the histogram documented in the validation report.
func TestLatencyP95Under500ms(t *testing.T) {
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

	// Tight poll so Windows-side fsnotify coalescing does not dominate the
	// histogram. Matches the Phase 3 brief note on the 250 ms baseline.
	watcher := mmdvmhost.NewWatcher(logDir, log, nil,
		mmdvmhost.WithPollInterval(50*time.Millisecond))
	parser := mmdvmhost.NewParser(log)
	pipeline := newCallPipeline(log, watcher, parser, calls, channel)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = pipeline.Run(ctx)
	}()

	// Subscriber.
	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	rec := &streamingRecorder{ResponseRecorder: httptest.NewRecorder(), pw: pw}

	subCtx, subCancel := context.WithCancel(ctx)
	defer subCancel()

	subReady := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = channel.Subscribe(subCtx, rec, "", func(*sse.Client) error {
			close(subReady)
			return nil
		})
	}()

	select {
	case <-subReady:
	case <-time.After(2 * time.Second):
		t.Fatal("subscriber never became ready")
	}
	time.Sleep(200 * time.Millisecond)

	// Reader goroutine pulls frames as fast as they arrive and records the
	// receive time per-UUID. We correlate uuids to write times and compute
	// deltas at the end.
	type rxFrame struct {
		uuid string
		kind string
		t    time.Time
	}
	rxCh := make(chan rxFrame, 512)
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		fr := newFrameReader(pr)
		for {
			frame, err := fr.next(10 * time.Second)
			if err != nil {
				return
			}
			t := time.Now()
			var kind string
			switch {
			case strings.Contains(frame, "event: call.started"):
				kind = "started"
			case strings.Contains(frame, "event: call.ended"):
				kind = "ended"
			default:
				continue
			}
			uuid := latencyExtractUUID(frame)
			rxCh <- rxFrame{uuid: uuid, kind: kind, t: t}
		}
	}()

	day := time.Now().UTC().Format("2006-01-02")
	logPath := filepath.Join(logDir, "MMDVM-"+day+".log")
	f, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("create log: %v", err)
	}

	const pairs = 50
	// We cannot know the uuid ahead of time (it is computed by the parser
	// from the line timestamp), so correlate by insertion order: each pair
	// emits exactly one started and one ended in deterministic order, and
	// the parser/hub preserve that order for a single file.
	startedWrites := make([]time.Time, 0, pairs)
	endedWrites := make([]time.Time, 0, pairs)

	for i := 0; i < pairs; i++ {
		src := fmt.Sprintf("310%04d", i+1)
		// Stagger start/end inside the same line-append burst but give each
		// pair a unique timestamp so the parser produces a fresh uuid.
		ts := time.Now().UTC()
		startLine := fmt.Sprintf(
			"M: %s DMR Slot 1, received network voice header from %s to TG 3100\n",
			ts.Format("2006-01-02 15:04:05.000"), src,
		)
		tStart := time.Now()
		if _, err := f.WriteString(startLine); err != nil {
			t.Fatalf("write start: %v", err)
		}
		_ = f.Sync()
		startedWrites = append(startedWrites, tStart)

		// Short gap so two adjacent pairs do not collapse into a single
		// fsnotify coalesced event.
		time.Sleep(15 * time.Millisecond)

		endTS := ts.Add(250 * time.Millisecond)
		endLine := fmt.Sprintf(
			"M: %s DMR Slot 1, received network end of voice transmission from %s to TG 3100, 0.3 seconds, 0%% packet loss, BER: 0.0%%\n",
			endTS.Format("2006-01-02 15:04:05.000"), src,
		)
		tEnd := time.Now()
		if _, err := f.WriteString(endLine); err != nil {
			t.Fatalf("write end: %v", err)
		}
		_ = f.Sync()
		endedWrites = append(endedWrites, tEnd)

		time.Sleep(15 * time.Millisecond)
	}
	_ = f.Close()

	// Collect the 100 receive frames (pairs * 2) with a generous deadline.
	startedRx := make([]time.Time, 0, pairs)
	endedRx := make([]time.Time, 0, pairs)
	deadline := time.After(30 * time.Second)
collect:
	for len(startedRx) < pairs || len(endedRx) < pairs {
		select {
		case rx := <-rxCh:
			switch rx.kind {
			case "started":
				startedRx = append(startedRx, rx.t)
			case "ended":
				endedRx = append(endedRx, rx.t)
			}
		case <-deadline:
			t.Fatalf("latency collect: only %d started / %d ended after 30s",
				len(startedRx), len(endedRx))
			break collect
		}
	}

	// We matched by order, so delta[i] = rx[i] - write[i]. Under heavy load
	// the parser could reorder, but fsnotify on a single file drains lines in
	// file order, and the parser is single-threaded, so preservation holds.
	deltas := make([]time.Duration, 0, pairs*2)
	for i := 0; i < pairs; i++ {
		deltas = append(deltas, startedRx[i].Sub(startedWrites[i]))
		deltas = append(deltas, endedRx[i].Sub(endedWrites[i]))
	}

	sort.Slice(deltas, func(i, j int) bool { return deltas[i] < deltas[j] })
	min := deltas[0]
	max := deltas[len(deltas)-1]
	p50 := deltas[len(deltas)/2]
	p95 := deltas[int(float64(len(deltas))*0.95)]

	t.Logf("latency over %d events  min=%s  p50=%s  p95=%s  max=%s",
		len(deltas), min, p50, p95, max)

	if p95 > 500*time.Millisecond {
		t.Errorf("p95 latency %s exceeds 500ms target (min=%s p50=%s max=%s)",
			p95, min, p50, max)
	}

	// --- Row-count parity checks
	subCancel()
	cancel()
	wg.Wait()

	var callsRows int
	if err := d.Reader.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM calls").Scan(&callsRows); err != nil {
		t.Fatalf("count calls: %v", err)
	}
	if callsRows != pairs {
		t.Errorf("calls table: expected %d rows, got %d", pairs, callsRows)
	}
	var heardRows int
	if err := d.Reader.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM heard").Scan(&heardRows); err != nil {
		t.Fatalf("count heard: %v", err)
	}
	if heardRows != pairs {
		t.Errorf("heard table: expected %d distinct callsigns, got %d", pairs, heardRows)
	}
}

func latencyExtractUUID(frame string) string {
	for _, line := range strings.Split(frame, "\n") {
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimPrefix(line, "data: ")
		var m map[string]json.RawMessage
		if err := json.Unmarshal([]byte(payload), &m); err != nil {
			return ""
		}
		if raw, ok := m["uuid"]; ok {
			var s string
			_ = json.Unmarshal(raw, &s)
			return s
		}
	}
	return ""
}
