package sse

import (
	"bufio"
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// sseRecorder wraps an httptest.ResponseRecorder with a manual buffer the
// test reads from. ResponseRecorder is not a Flusher by default (it is, in
// modern Go, but the Flush is a no-op), and more importantly its body is
// only visible after the handler returns. We need streaming visibility, so
// we use an io.Pipe.
type streamRecorder struct {
	*httptest.ResponseRecorder
	pw *io.PipeWriter
}

func (s *streamRecorder) Write(p []byte) (int, error) {
	return s.pw.Write(p)
}

func (s *streamRecorder) Flush() {}

func newStreamRecorder() (*streamRecorder, *bufio.Reader, func()) {
	pr, pw := io.Pipe()
	rec := &streamRecorder{
		ResponseRecorder: httptest.NewRecorder(),
		pw:               pw,
	}
	return rec, bufio.NewReader(pr), func() {
		_ = pw.Close()
		_ = pr.Close()
	}
}

// readFrame pulls one SSE frame (terminated by a blank line) from r.
func readFrame(t *testing.T, r *bufio.Reader, timeout time.Duration) string {
	t.Helper()
	ch := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		var b strings.Builder
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				errCh <- err
				return
			}
			b.WriteString(line)
			if line == "\n" || line == "\r\n" {
				ch <- b.String()
				return
			}
		}
	}()
	select {
	case s := <-ch:
		return s
	case err := <-errCh:
		t.Fatalf("readFrame: %v", err)
	case <-time.After(timeout):
		t.Fatalf("readFrame: timed out after %s", timeout)
	}
	return ""
}

func TestChannelPublishFanOut(t *testing.T) {
	h := NewHub(nil)
	ch := h.Channel("calls")

	rec1, r1, stop1 := newStreamRecorder()
	rec2, r2, stop2 := newStreamRecorder()
	defer stop1()
	defer stop2()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = ch.Subscribe(ctx, rec1, "", nil)
	}()
	go func() {
		defer wg.Done()
		_ = ch.Subscribe(ctx, rec2, "", nil)
	}()

	// Wait for both subscribers to register.
	for waited := 0; ch.Subscribers() < 2 && waited < 1000; waited++ {
		time.Sleep(time.Millisecond)
	}
	if ch.Subscribers() != 2 {
		t.Fatalf("subscribers = %d, want 2", ch.Subscribers())
	}

	ch.Publish("call.started", map[string]any{"uuid": "abc"})

	for _, r := range []*bufio.Reader{r1, r2} {
		frame := readFrame(t, r, time.Second)
		if !strings.Contains(frame, "event: call.started") {
			t.Errorf("want call.started, got %q", frame)
		}
		if !strings.Contains(frame, `"uuid":"abc"`) {
			t.Errorf("want uuid in data, got %q", frame)
		}
		if !strings.Contains(frame, "id: 1") {
			t.Errorf("want id: 1, got %q", frame)
		}
	}

	cancel()
	wg.Wait()
}

func TestChannelReplayAfterLastEventID(t *testing.T) {
	h := NewHub(nil)
	ch := h.Channel("calls")

	ch.Publish("call.started", map[string]any{"n": 1})
	ch.Publish("call.ended", map[string]any{"n": 2})
	ch.Publish("call.started", map[string]any{"n": 3})

	rec, rdr, stop := newStreamRecorder()
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		_ = ch.Subscribe(ctx, rec, "1", nil)
		close(done)
	}()

	f1 := readFrame(t, rdr, time.Second)
	if !strings.Contains(f1, "id: 2") {
		t.Errorf("want replay id:2 first, got %q", f1)
	}
	f2 := readFrame(t, rdr, time.Second)
	if !strings.Contains(f2, "id: 3") {
		t.Errorf("want replay id:3 next, got %q", f2)
	}

	cancel()
	<-done
}

func TestChannelReplayOverflowSynthetic(t *testing.T) {
	h := NewHub(nil)
	ch := h.Channel("calls")

	// Publish past the ring capacity. Request resume from ID 1 — by then the
	// oldest events have rolled off and we should see an overflow frame.
	for i := 0; i < DefaultBufferSize+5; i++ {
		ch.Publish("call.started", map[string]any{"n": i})
	}

	rec, rdr, stop := newStreamRecorder()
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		_ = ch.Subscribe(ctx, rec, "1", nil)
		close(done)
	}()

	f := readFrame(t, rdr, time.Second)
	if !strings.Contains(f, "event: overflow") {
		t.Errorf("want overflow synthetic on resume miss, got %q", f)
	}

	cancel()
	<-done
}

func TestChannelHeartbeat(t *testing.T) {
	orig := heartbeatOverride
	heartbeatOverride = 50 * time.Millisecond
	defer func() { heartbeatOverride = orig }()

	h := NewHub(nil)
	ch := h.Channel("calls")

	rec, rdr, stop := newStreamRecorder()
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		_ = ch.Subscribe(ctx, rec, "", nil)
		close(done)
	}()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		line, err := rdr.ReadString('\n')
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		if strings.HasPrefix(line, ": keepalive") {
			cancel()
			<-done
			return
		}
	}
	t.Fatal("no keepalive comment seen within 1s")
}

func TestChannelOverflowDropsOldest(t *testing.T) {
	// Unit-test enqueue directly without a live HTTP writer. Construct a
	// synthetic Client with a small buffer, push past capacity, and assert
	// the dropped counter bumps. The wire-format test above covers the
	// overflow-frame emission path end-to-end via the ring buffer.
	ch := newChannel("calls", nil)
	cl := &Client{
		channel: ch,
		queue:   make(chan Event, 4),
	}

	for i := 0; i < 20; i++ {
		cl.enqueue(Event{Name: "call.started", ID: int64(i + 1)})
	}

	cl.mu.Lock()
	dropped := cl.dropped
	cl.mu.Unlock()
	if dropped == 0 {
		t.Errorf("dropped counter should be > 0 after overflow, got 0")
	}
	if len(cl.queue) > cap(cl.queue) {
		t.Errorf("queue exceeded cap: %d > %d", len(cl.queue), cap(cl.queue))
	}
}
