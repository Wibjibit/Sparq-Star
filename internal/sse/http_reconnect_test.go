package sse

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// mountChannelHandler wires a Channel up to net/http. It blocks inside
// Subscribe until the request context is cancelled, exactly like the
// production /events/calls handler. The handler reads Last-Event-ID from the
// request header so we can drive the reconnect scenarios with a real client.
func mountChannelHandler(ch *Channel) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = ch.Subscribe(r.Context(), w, r.Header.Get("Last-Event-ID"), nil)
	})
}

// readFrameLine reads one SSE frame from rdr (blank-line terminated) with a
// bounded deadline. Any read error fails the test.
func readFrameLine(t *testing.T, rdr *bufio.Reader, timeout time.Duration) string {
	t.Helper()
	type result struct {
		s   string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		var sb strings.Builder
		for {
			line, err := rdr.ReadString('\n')
			if err != nil {
				ch <- result{s: sb.String(), err: err}
				return
			}
			sb.WriteString(line)
			if line == "\n" || line == "\r\n" {
				ch <- result{s: sb.String()}
				return
			}
		}
	}()
	select {
	case r := <-ch:
		if r.err != nil {
			t.Fatalf("readFrame: %v", r.err)
		}
		return r.s
	case <-time.After(timeout):
		t.Fatalf("readFrame: timeout after %s", timeout)
	}
	return ""
}

// TestHTTPReconnectWithLastEventID covers matrix row 3: the full HTTP-layer
// reconnect path. We attach via httptest.NewServer, fire 10 events, drop the
// connection, reconnect with Last-Event-ID set to 7, and assert the client
// sees exactly events 8, 9, 10 with no duplicates or dropped frames.
func TestHTTPReconnectWithLastEventID(t *testing.T) {
	h := NewHub(nil)
	ch := h.Channel("calls")

	srv := httptest.NewServer(mountChannelHandler(ch))
	defer srv.Close()

	// --- First connection: subscribe, fire 10 events, read first 7, drop.
	req1, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()
	req1 = req1.WithContext(ctx1)

	client := &http.Client{Timeout: 0}
	resp1, err := client.Do(req1)
	if err != nil {
		t.Fatalf("first request: %v", err)
	}

	// Wait for the subscription to register so Publish fans out to us.
	waitSubscribers(t, ch, 1, time.Second)

	for i := 1; i <= 10; i++ {
		ch.Publish("call.started", map[string]any{"n": i})
	}

	rdr1 := bufio.NewReader(resp1.Body)
	seen := make([]int, 0, 7)
	for len(seen) < 7 {
		frame := readFrameLine(t, rdr1, 2*time.Second)
		id := extractID(frame)
		if id > 0 {
			seen = append(seen, int(id))
		}
	}
	for i, id := range seen {
		if id != i+1 {
			t.Fatalf("first-conn frame ordering: seen[%d]=%d (want %d)", i, id, i+1)
		}
	}

	// Drop the connection client-side.
	resp1.Body.Close()
	cancel1()

	// Wait until the hub has pruned the dead client.
	waitSubscribers(t, ch, 0, time.Second)

	// --- Reconnect with Last-Event-ID: 7 and read replay + any remaining.
	req2, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	req2.Header.Set("Last-Event-ID", "7")
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	req2 = req2.WithContext(ctx2)

	resp2, err := client.Do(req2)
	if err != nil {
		t.Fatalf("second request: %v", err)
	}
	defer resp2.Body.Close()

	rdr2 := bufio.NewReader(resp2.Body)

	// Replay should yield ids 8, 9, 10 in order, no more.
	replay := make([]int, 0, 3)
	for len(replay) < 3 {
		frame := readFrameLine(t, rdr2, 2*time.Second)
		if strings.Contains(frame, "event: overflow") {
			t.Fatalf("unexpected overflow frame on reconnect: %q", frame)
		}
		id := extractID(frame)
		if id > 0 {
			replay = append(replay, int(id))
		}
	}
	wantReplay := []int{8, 9, 10}
	for i, got := range replay {
		if got != wantReplay[i] {
			t.Fatalf("reconnect replay[%d] = %d, want %d (all: %v)", i, got, wantReplay[i], replay)
		}
	}

	// Fire one more live event and confirm id = 11 (no gap, no dup).
	ch.Publish("call.started", map[string]any{"n": 11})
	frame := readFrameLine(t, rdr2, 2*time.Second)
	if id := extractID(frame); id != 11 {
		t.Fatalf("live post-reconnect id = %d, want 11 (frame %q)", id, frame)
	}

	cancel2()
}

// TestHTTPReconnectOverflow exercises the stale-id case: publish more than
// DefaultBufferSize (64) events, then reconnect with Last-Event-ID: 1. The
// original id 1 has rolled off the ring, so the hub must emit a synthetic
// overflow frame instead of silently skipping.
func TestHTTPReconnectOverflow(t *testing.T) {
	h := NewHub(nil)
	ch := h.Channel("calls")

	srv := httptest.NewServer(mountChannelHandler(ch))
	defer srv.Close()

	// Publish past ring capacity with no subscriber - that fills the ring.
	for i := 0; i < DefaultBufferSize+10; i++ {
		ch.Publish("call.started", map[string]any{"n": i})
	}

	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	req.Header.Set("Last-Event-ID", "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req = req.WithContext(ctx)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("reconnect: %v", err)
	}
	defer resp.Body.Close()

	rdr := bufio.NewReader(resp.Body)
	first := readFrameLine(t, rdr, 2*time.Second)
	if !strings.Contains(first, "event: overflow") {
		t.Fatalf("expected synthetic overflow on stale Last-Event-ID, got %q", first)
	}
	cancel()
}

// waitSubscribers polls ch.Subscribers() until it reports want or the deadline
// expires. Used because Subscribe registers asynchronously from the client's
// point of view.
func waitSubscribers(t *testing.T, ch *Channel, want int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ch.Subscribers() == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("subscribers = %d, want %d", ch.Subscribers(), want)
}

// extractID returns the integer in an SSE `id: <n>` line, or -1 if missing.
func extractID(frame string) int64 {
	for _, line := range strings.Split(frame, "\n") {
		if !strings.HasPrefix(line, "id: ") {
			continue
		}
		var n int64
		if _, err := fmt.Sscanf(line, "id: %d", &n); err == nil {
			return n
		}
	}
	return -1
}
