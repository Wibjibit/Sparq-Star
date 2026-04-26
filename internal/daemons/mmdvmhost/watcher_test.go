package mmdvmhost

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock returns whatever time the caller last stored via set().
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock(t time.Time) *fakeClock { return &fakeClock{t: t} }

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

// appendLines atomically appends `lines` (each with a trailing \n added) to
// path, creating it if missing.
func appendLines(t *testing.T, path string, lines ...string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	for _, l := range lines {
		if _, err := f.WriteString(l + "\n"); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
}

// collect drains up to `want` events from out or fails after `deadline`.
func collect(t *testing.T, out <-chan LineEvent, want int, deadline time.Duration) []LineEvent {
	t.Helper()
	got := make([]LineEvent, 0, want)
	timer := time.NewTimer(deadline)
	defer timer.Stop()
	for len(got) < want {
		select {
		case ev := <-out:
			got = append(got, ev)
		case <-timer.C:
			t.Fatalf("timeout waiting for %d events, got %d: %#v", want, len(got), got)
		}
	}
	return got
}

func TestWatcherTailsTodayFile(t *testing.T) {
	dir := t.TempDir()
	clock := newFakeClock(time.Date(2026, 4, 18, 12, 0, 0, 0, time.UTC))

	today := filepath.Join(dir, "MMDVM-2026-04-18.log")
	// Pre-create: watcher seeks to EOF on open, so these lines must NOT
	// be forwarded.
	appendLines(t, today, "pre-existing line that must be ignored")

	w := NewWatcher(dir, nil, clock.now, WithPollInterval(50*time.Millisecond))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan LineEvent, 16)
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx, out) }()

	// Give Run a moment to open the existing file at EOF.
	time.Sleep(150 * time.Millisecond)

	appendLines(t, today, "first live line", "second live line")

	got := collect(t, out, 2, 2*time.Second)
	if got[0].Line != "first live line" {
		t.Errorf("got[0].Line = %q", got[0].Line)
	}
	if got[1].Line != "second live line" {
		t.Errorf("got[1].Line = %q", got[1].Line)
	}
	wantDay := time.Date(2026, 4, 18, 0, 0, 0, 0, time.UTC)
	if !got[0].FileDay.Equal(wantDay) {
		t.Errorf("FileDay = %s, want %s", got[0].FileDay, wantDay)
	}
	if got[0].ByteOffset <= 0 {
		t.Errorf("ByteOffset must advance past zero, got %d", got[0].ByteOffset)
	}
	if got[1].ByteOffset <= got[0].ByteOffset {
		t.Errorf("ByteOffset must strictly increase: %d -> %d", got[0].ByteOffset, got[1].ByteOffset)
	}

	cancel()
	if err := <-done; err != nil {
		t.Errorf("Run returned error: %v", err)
	}
}

func TestWatcherUTCMidnightRollover(t *testing.T) {
	dir := t.TempDir()
	clock := newFakeClock(time.Date(2026, 4, 18, 23, 59, 59, 0, time.UTC))

	yesterday := filepath.Join(dir, "MMDVM-2026-04-18.log")
	today := filepath.Join(dir, "MMDVM-2026-04-19.log")
	// The old file exists; the new one does not yet.
	if err := os.WriteFile(yesterday, []byte{}, 0o644); err != nil {
		t.Fatalf("create yesterday: %v", err)
	}

	w := NewWatcher(dir, nil, clock.now, WithPollInterval(50*time.Millisecond))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan LineEvent, 16)
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx, out) }()
	time.Sleep(150 * time.Millisecond)

	// Late line to yesterday's file, still on 2026-04-18 wall clock.
	appendLines(t, yesterday, "terminator 23:59:59")

	// Advance clock to 30 s into the new UTC day; yesterday is still
	// active (within the 60 s window). Create the new day file with a
	// starter line.
	clock.set(time.Date(2026, 4, 19, 0, 0, 30, 0, time.UTC))
	appendLines(t, today, "first line of new day")

	// Also append another late line to yesterday after rollover.
	appendLines(t, yesterday, "late flush still yesterday")

	got := collect(t, out, 3, 3*time.Second)
	byDay := map[string][]string{}
	for _, ev := range got {
		k := ev.FileDay.Format("2006-01-02")
		byDay[k] = append(byDay[k], ev.Line)
	}

	if len(byDay["2026-04-18"]) != 2 {
		t.Errorf("expected 2 yesterday lines, got %v", byDay["2026-04-18"])
	}
	if len(byDay["2026-04-19"]) != 1 {
		t.Errorf("expected 1 today line, got %v", byDay["2026-04-19"])
	}

	// Advance clock past the lookback window. The watcher's 1 s rollover
	// ticker should close the yesterday tail.
	clock.set(time.Date(2026, 4, 19, 0, 1, 30, 0, time.UTC))
	// Give the ticker time to fire.
	time.Sleep(1500 * time.Millisecond)

	// Any further writes to yesterday's file must be ignored.
	appendLines(t, yesterday, "too late, past lookback")
	appendLines(t, today, "next today line")

	more := collect(t, out, 1, 2*time.Second)
	if more[0].Line != "next today line" {
		t.Errorf("expected today line, got %q", more[0].Line)
	}
	// Drain any stragglers with a short deadline. Under the correct
	// implementation the "too late" line never arrives.
	select {
	case ev := <-out:
		t.Errorf("received event past lookback: %+v", ev)
	case <-time.After(500 * time.Millisecond):
	}

	cancel()
	if err := <-done; err != nil {
		t.Errorf("Run returned error: %v", err)
	}
}

func TestWatcherIgnoresUnrelatedFiles(t *testing.T) {
	dir := t.TempDir()
	clock := newFakeClock(time.Date(2026, 4, 18, 12, 0, 0, 0, time.UTC))

	today := filepath.Join(dir, "MMDVM-2026-04-18.log")
	other := filepath.Join(dir, "DMRGateway-2026-04-18.log")

	w := NewWatcher(dir, nil, clock.now, WithPollInterval(50*time.Millisecond))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan LineEvent, 16)
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx, out) }()
	time.Sleep(150 * time.Millisecond)

	appendLines(t, other, "this is the wrong daemon, ignore me")
	appendLines(t, today, "this one counts")

	got := collect(t, out, 1, 2*time.Second)
	if got[0].Line != "this one counts" {
		t.Errorf("got %q", got[0].Line)
	}

	select {
	case ev := <-out:
		t.Errorf("unexpected extra event: %+v", ev)
	case <-time.After(250 * time.Millisecond):
	}

	cancel()
	if err := <-done; err != nil {
		t.Errorf("Run returned error: %v", err)
	}
}

func TestWatcherRejectsPatternWithoutDateTokens(t *testing.T) {
	dir := t.TempDir()
	w := NewWatcher(dir, nil, nil, WithPattern("MMDVM-static.log"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan LineEvent, 1)
	err := w.Run(ctx, out)
	if err == nil {
		t.Fatal("expected error for pattern without date tokens")
	}
}

func TestWatcherRejectsNilChannel(t *testing.T) {
	w := NewWatcher(t.TempDir(), nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := w.Run(ctx, nil); err == nil {
		t.Fatal("expected error for nil channel")
	}
}

func TestWatcherPartialLineWaitsForNewline(t *testing.T) {
	dir := t.TempDir()
	clock := newFakeClock(time.Date(2026, 4, 18, 12, 0, 0, 0, time.UTC))

	today := filepath.Join(dir, "MMDVM-2026-04-18.log")

	w := NewWatcher(dir, nil, clock.now, WithPollInterval(50*time.Millisecond))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan LineEvent, 4)
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx, out) }()
	time.Sleep(150 * time.Millisecond)

	// Write a partial line (no newline yet).
	f, err := os.OpenFile(today, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := f.WriteString("half a line "); err != nil {
		t.Fatalf("write partial: %v", err)
	}
	_ = f.Close()

	// The watcher must not forward the partial.
	select {
	case ev := <-out:
		t.Fatalf("partial line was forwarded: %+v", ev)
	case <-time.After(400 * time.Millisecond):
	}

	// Finish the line with a trailing newline.
	appendLines(t, today, "rest of line")

	// We expect ONE event, joining the partial and the completion. Note
	// that appendLines adds a \n after "rest of line" but NOT after the
	// earlier partial — so the complete logical line is
	// "half a line rest of line".
	var counter atomic.Int32
	go func() {
		for range out {
			counter.Add(1)
		}
	}()

	deadline := time.After(2 * time.Second)
outer:
	for {
		select {
		case <-deadline:
			break outer
		default:
			if counter.Load() >= 1 {
				break outer
			}
			time.Sleep(25 * time.Millisecond)
		}
	}
	if counter.Load() != 1 {
		t.Errorf("expected exactly 1 event, got %d", counter.Load())
	}

	cancel()
	if err := <-done; err != nil {
		t.Errorf("Run returned error: %v", err)
	}
}
