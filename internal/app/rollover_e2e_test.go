package app

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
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

// fakeClock satisfies mmdvmhost.NewWatcher's clock func; copy of the private
// helper in the mmdvmhost package, repeated here because it is unexported.
type rolloverClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *rolloverClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *rolloverClock) set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

// TestRolloverEndToEnd drives the full watcher -> parser -> repo -> hub
// pipeline across a UTC-midnight boundary. A DMR call header lands in the
// 2024-05-14 file at 23:59:58 UTC; the matching terminator lands in the
// 2024-05-15 file at 00:00:01 UTC, inside the 60 s look-back window the
// watcher keeps yesterday's tail open for. The assertion is that the
// subscriber sees exactly ONE call.started and ONE call.ended, and the
// uuid matches across both frames.
func TestRolloverEndToEnd(t *testing.T) {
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

	// Seed the yesterday file BEFORE starting the watcher so the watcher opens
	// it at EOF (matching production: the file existed before boot). This
	// proves the 60 s lookback path - not a fresh-file CREATE event.
	clock := &rolloverClock{t: time.Date(2024, 5, 14, 23, 59, 57, 0, time.UTC)}
	yesterday := filepath.Join(logDir, "MMDVM-2024-05-14.log")
	if err := os.WriteFile(yesterday, []byte{}, 0o644); err != nil {
		t.Fatalf("create yesterday: %v", err)
	}

	watcher := mmdvmhost.NewWatcher(logDir, log, clock.now,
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

	// --- Step 1: append the voice-header line to the yesterday file while
	// the wall clock says 23:59:58 UTC.
	clock.set(time.Date(2024, 5, 14, 23, 59, 58, 0, time.UTC))
	fYesterday, err := os.OpenFile(yesterday, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open yesterday: %v", err)
	}
	if _, err := fYesterday.WriteString(
		"M: 2024-05-14 23:59:58.000 DMR Slot 2, received network voice header from 3023456 to TG 3100\n",
	); err != nil {
		t.Fatalf("write yesterday: %v", err)
	}
	_ = fYesterday.Sync()
	_ = fYesterday.Close()

	// --- Step 2: advance clock into the new UTC day inside the 60 s lookback
	// window and CREATE the next-day file with the terminator line.
	clock.set(time.Date(2024, 5, 15, 0, 0, 1, 500_000_000, time.UTC))
	today := filepath.Join(logDir, "MMDVM-2024-05-15.log")
	fToday, err := os.Create(today)
	if err != nil {
		t.Fatalf("create today: %v", err)
	}
	if _, err := fToday.WriteString(
		"M: 2024-05-15 00:00:01.500 DMR Slot 2, received network end of voice transmission from 3023456 to TG 3100, 3.5 seconds, 0% packet loss, BER: 0.0%\n",
	); err != nil {
		t.Fatalf("write today: %v", err)
	}
	_ = fToday.Sync()
	_ = fToday.Close()

	// --- Collect frames. We expect call.started then call.ended, no others.
	rdr := newFrameReader(pr)
	started := waitForEvent(t, rdr, "call.started", 5*time.Second)
	ended := waitForEvent(t, rdr, "call.ended", 5*time.Second)

	sUUID := extractJSONField(t, started, "uuid")
	eUUID := extractJSONField(t, ended, "uuid")
	if sUUID == "" || sUUID != eUUID {
		t.Errorf("uuid mismatch across rollover: started=%q ended=%q", sUUID, eUUID)
	}

	// The parser computes duration from the log's own "3.5 seconds" body, not
	// from wall-clock subtraction - but even the wall-clock value (3.5 s) is
	// consistent, so both sources agree.
	if !strings.Contains(ended, `"duration_ms":3500`) {
		t.Errorf("expected 3.5 s duration, got %q", ended)
	}

	// Drain briefly: there must be no third call-frame.
	extra := drainUntilIdle(pr, 500*time.Millisecond)
	for _, f := range extra {
		if strings.Contains(f, "event: call.") {
			t.Errorf("unexpected extra call frame after rollover: %q", f)
		}
	}

	// Row-count checks: one row in calls, closed, and one heard aggregate.
	subCancel()
	cancel()
	wg.Wait()

	var count int
	if err := d.Reader.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM calls WHERE ended_at IS NOT NULL").Scan(&count); err != nil {
		t.Fatalf("count calls: %v", err)
	}
	if count != 1 {
		t.Errorf("calls table: expected 1 ended row, got %d", count)
	}
	var heard int
	if err := d.Reader.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM heard").Scan(&heard); err != nil {
		t.Fatalf("count heard: %v", err)
	}
	if heard != 1 {
		t.Errorf("heard table: expected 1 row, got %d", heard)
	}
}

// --- small SSE wire helpers -------------------------------------------------
// waitForEvent reads frames until one matches `event: <name>`.

type frameReader struct {
	r *io.PipeReader
	b []byte
}

func newFrameReader(r *io.PipeReader) *frameReader { return &frameReader{r: r} }

// next reads one SSE frame (terminated by a blank line) from the pipe.
func (fr *frameReader) next(timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	type result struct {
		s   string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		var sb strings.Builder
		buf := make([]byte, 1)
		for {
			n, err := fr.r.Read(buf)
			if n > 0 {
				sb.WriteByte(buf[0])
				s := sb.String()
				if len(s) >= 2 && s[len(s)-2:] == "\n\n" {
					ch <- result{s: s}
					return
				}
			}
			if err != nil {
				ch <- result{err: err}
				return
			}
		}
	}()
	select {
	case r := <-ch:
		return r.s, r.err
	case <-time.After(time.Until(deadline)):
		return "", context.DeadlineExceeded
	}
}

func waitForEvent(t *testing.T, fr *frameReader, name string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		remaining := time.Until(deadline)
		frame, err := fr.next(remaining)
		if err != nil {
			t.Fatalf("waiting for %s: %v", name, err)
		}
		if strings.Contains(frame, "event: "+name) {
			return frame
		}
	}
	t.Fatalf("never saw event %q within %s", name, timeout)
	return ""
}

// drainUntilIdle returns any frames that arrive within the timeout.
func drainUntilIdle(r *io.PipeReader, wait time.Duration) []string {
	out := []string{}
	done := make(chan struct{})
	go func() {
		time.Sleep(wait)
		_ = r.Close()
		close(done)
	}()
	fr := newFrameReader(r)
	for {
		frame, err := fr.next(wait)
		if err != nil {
			return out
		}
		out = append(out, frame)
		select {
		case <-done:
			return out
		default:
		}
	}
}

func extractJSONField(t *testing.T, frame, key string) string {
	t.Helper()
	// Frame looks like `id: 1\nevent: call.started\ndata: {...}\n\n`.
	for _, line := range strings.Split(frame, "\n") {
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimPrefix(line, "data: ")
		var m map[string]json.RawMessage
		if err := json.Unmarshal([]byte(payload), &m); err != nil {
			return ""
		}
		raw, ok := m[key]
		if !ok {
			return ""
		}
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return ""
		}
		switch x := v.(type) {
		case string:
			return x
		case float64:
			return strings.TrimRight(strings.TrimRight(strings.TrimSpace(string(raw)), "0"), ".")
		}
		return string(raw)
	}
	return ""
}
