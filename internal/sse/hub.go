// Package sse implements the Server-Sent Events fan-out used by sparq-web.
//
// A single Hub owns many named Channels; each Channel owns a set of Clients.
// Publishers call Channel.Publish once and the hub fans the frame out to every
// subscriber via a bounded per-client ring. On overflow we drop oldest and
// send a synthetic {event:"overflow", dropped:N} frame so the client knows to
// re-fetch via REST — this mirrors the policy in
// Plans/sse-channel-registry.md.
//
// The hub is intentionally scheduler-free: one goroutine per Client reads
// from the ring and writes to the HTTP response. Publishing is a non-blocking
// enqueue so a slow client cannot stall the producer. Heartbeat comments are
// emitted by each client goroutine, not a shared timer, so a wedged client
// cannot starve the others.
package sse

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// DefaultBufferSize is the per-client ring depth. Chosen to match
// Plans/sse-channel-registry.md ("drop-oldest per client, ring of 64").
const DefaultBufferSize = 64

// DefaultHeartbeat is the idle-timeout defeater cadence.
const DefaultHeartbeat = 15 * time.Second

// heartbeatOverride is a test-only hook. When non-zero it replaces
// DefaultHeartbeat inside Subscribe, so fast tests don't wait 15 s for a
// keepalive frame. Production code never touches this.
var heartbeatOverride time.Duration

// Event is one frame delivered to subscribers. Name maps to the SSE `event:`
// line, Data becomes `data:` (marshalled as JSON if not already []byte), and
// ID is the `id:` line used for Last-Event-ID resume.
type Event struct {
	Name string
	Data any
	ID   int64
}

// Hub is the top-level event bus. One per process. Safe for concurrent use.
type Hub struct {
	log *slog.Logger

	mu       sync.Mutex
	channels map[string]*Channel
}

// NewHub builds a Hub. A nil logger is replaced with slog.Default().
func NewHub(log *slog.Logger) *Hub {
	if log == nil {
		log = slog.Default()
	}
	return &Hub{
		log:      log,
		channels: make(map[string]*Channel),
	}
}

// Channel returns the named Channel, creating it on first reference. The
// returned pointer is stable across calls — callers can cache it.
func (h *Hub) Channel(name string) *Channel {
	h.mu.Lock()
	defer h.mu.Unlock()
	c, ok := h.channels[name]
	if !ok {
		c = newChannel(name, h.log)
		h.channels[name] = c
	}
	return c
}

// Channel is the fan-out point for one named SSE stream. Each Client
// subscribes to one Channel; publishing is a non-blocking enqueue onto
// every Client's bounded ring.
type Channel struct {
	name string
	log  *slog.Logger
	seq  atomic.Int64

	mu      sync.Mutex
	clients map[*Client]struct{}
	ring    *ring
}

func newChannel(name string, log *slog.Logger) *Channel {
	return &Channel{
		name:    name,
		log:     log,
		clients: make(map[*Client]struct{}),
		ring:    newRing(DefaultBufferSize),
	}
}

// Name returns the channel name — handy for log lines.
func (c *Channel) Name() string { return c.name }

// Publish emits one event to every subscriber. The returned ID is also
// written to the channel's replay ring so reconnecting clients can resume.
func (c *Channel) Publish(name string, data any) int64 {
	id := c.seq.Add(1)
	ev := Event{Name: name, Data: data, ID: id}

	c.mu.Lock()
	c.ring.push(ev)
	subs := make([]*Client, 0, len(c.clients))
	for cl := range c.clients {
		subs = append(subs, cl)
	}
	c.mu.Unlock()

	for _, cl := range subs {
		cl.enqueue(ev)
	}
	return id
}

// Subscribers reports how many live clients the channel currently has.
func (c *Channel) Subscribers() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.clients)
}

// Subscribe attaches a new HTTP response to the channel, writes initial
// priming frames (replay from Last-Event-ID if present), and blocks until
// the context is cancelled, the client disconnects, or the HTTP writer
// returns an error. Callers typically invoke this from an http.Handler.
//
// initial is optional; when non-nil it runs after the handshake but before
// the client begins receiving live events. It is the hook the caller uses
// to emit a "here is the current snapshot" frame (for /events/calls that is
// the `calls.recent` event containing the last 50 rows). An error returned
// by initial aborts the subscription.
func (c *Channel) Subscribe(
	ctx context.Context,
	w http.ResponseWriter,
	lastEventID string,
	initial func(*Client) error,
) error {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("sse: ResponseWriter on %s is not a Flusher", c.name)
	}

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	cl := &Client{
		channel: c,
		w:       w,
		flusher: flusher,
		queue:   make(chan Event, DefaultBufferSize),
	}

	c.mu.Lock()
	c.clients[cl] = struct{}{}
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.clients, cl)
		c.mu.Unlock()
	}()

	if lastEventID != "" {
		if last, err := strconv.ParseInt(lastEventID, 10, 64); err == nil {
			replay := c.replayAfter(last)
			if replay == nil {
				if werr := cl.writeEvent(Event{
					Name: "overflow",
					Data: map[string]any{"dropped": -1},
					ID:   c.seq.Load(),
				}); werr != nil {
					return werr
				}
			} else {
				for _, ev := range replay {
					if werr := cl.writeEvent(ev); werr != nil {
						return werr
					}
				}
			}
		}
	}

	if initial != nil {
		if err := initial(cl); err != nil {
			return err
		}
	}

	hbInterval := DefaultHeartbeat
	if heartbeatOverride > 0 {
		hbInterval = heartbeatOverride
	}
	heartbeat := time.NewTicker(hbInterval)
	defer heartbeat.Stop()

	var reportedDropped int64
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev := <-cl.queue:
			cl.mu.Lock()
			dropped := cl.dropped
			cl.mu.Unlock()
			if dropped > reportedDropped {
				if err := cl.writeEvent(Event{
					Name: "overflow",
					Data: map[string]any{"dropped": dropped - reportedDropped},
					ID:   ev.ID,
				}); err != nil {
					return err
				}
				reportedDropped = dropped
			}
			if err := cl.writeEvent(ev); err != nil {
				return err
			}
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return err
			}
			flusher.Flush()
		}
	}
}

// replayAfter returns every ring-resident event with ID strictly greater than
// `since`. Returns nil if the requested resume point has already rolled off
// the ring — the caller should synthesise an overflow frame in that case.
func (c *Channel) replayAfter(since int64) []Event {
	c.mu.Lock()
	defer c.mu.Unlock()

	snap := c.ring.snapshot()
	if len(snap) == 0 {
		return []Event{}
	}
	if since < snap[0].ID-1 {
		return nil
	}
	out := make([]Event, 0, len(snap))
	for _, ev := range snap {
		if ev.ID > since {
			out = append(out, ev)
		}
	}
	return out
}

// Client is a single SSE subscriber. One per HTTP connection. The zero
// value is not usable; clients are built inside Subscribe.
type Client struct {
	channel *Channel
	w       http.ResponseWriter
	flusher http.Flusher
	queue   chan Event

	mu      sync.Mutex
	dropped int64
}

// Send is the public hook the Subscribe.initial callback uses to push a
// snapshot frame. It bypasses the ring (those are for live events only) and
// writes directly to the wire.
func (cl *Client) Send(name string, data any) error {
	return cl.writeEvent(Event{Name: name, Data: data, ID: cl.channel.seq.Load()})
}

// enqueue is the non-blocking publisher path. If the queue is full, drop
// one oldest event to make room for the new one and bump the dropped
// counter. The writer goroutine notices the counter jump and pushes a
// synthetic overflow frame ahead of the next live event.
func (cl *Client) enqueue(ev Event) {
	for {
		select {
		case cl.queue <- ev:
			return
		default:
		}
		select {
		case <-cl.queue:
			cl.mu.Lock()
			cl.dropped++
			cl.mu.Unlock()
		default:
			// Queue is neither full nor empty — race with writer goroutine
			// draining it. Loop back around and try the send again.
		}
	}
}

func (cl *Client) writeEvent(ev Event) error {
	payload, err := marshalData(ev.Data)
	if err != nil {
		return err
	}
	if ev.ID > 0 {
		if _, err := fmt.Fprintf(cl.w, "id: %d\n", ev.ID); err != nil {
			return err
		}
	}
	if ev.Name != "" {
		if _, err := fmt.Fprintf(cl.w, "event: %s\n", ev.Name); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(cl.w, "data: %s\n\n", payload); err != nil {
		return err
	}
	cl.flusher.Flush()
	return nil
}

// marshalData accepts either pre-marshalled bytes (so a hot publisher can
// avoid re-encoding per subscriber) or any JSON-marshallable value.
func marshalData(v any) ([]byte, error) {
	switch t := v.(type) {
	case nil:
		return []byte("null"), nil
	case []byte:
		return t, nil
	case string:
		return json.Marshal(t)
	default:
		return json.Marshal(v)
	}
}

// ring is a fixed-capacity FIFO. Newest event at tail, oldest drops off the
// head when full.
type ring struct {
	buf  []Event
	head int
	size int
}

func newRing(cap int) *ring {
	if cap <= 0 {
		cap = DefaultBufferSize
	}
	return &ring{buf: make([]Event, cap)}
}

func (r *ring) push(ev Event) {
	if r.size < len(r.buf) {
		idx := (r.head + r.size) % len(r.buf)
		r.buf[idx] = ev
		r.size++
		return
	}
	r.buf[r.head] = ev
	r.head = (r.head + 1) % len(r.buf)
}

func (r *ring) snapshot() []Event {
	out := make([]Event, 0, r.size)
	for i := 0; i < r.size; i++ {
		out = append(out, r.buf[(r.head+i)%len(r.buf)])
	}
	return out
}
