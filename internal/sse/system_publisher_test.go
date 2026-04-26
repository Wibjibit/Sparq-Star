package sse

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
	"github.com/Wibjibit/Sparq-Star/internal/sysinfo"
)

type fakePubReader struct {
	calls atomic.Int32
	snap  sysinfo.Snapshot
}

func (f *fakePubReader) Snapshot(_ context.Context) sysinfo.Snapshot {
	f.calls.Add(1)
	return f.snap
}

type fakePubHelper struct {
	calls    atomic.Int32
	versions map[string]string
	err      error
}

func (f *fakePubHelper) SystemInfo(_ context.Context) (*helperclient.SystemInfoResult, error) {
	f.calls.Add(1)
	if f.err != nil {
		return nil, f.err
	}
	return &helperclient.SystemInfoResult{Versions: f.versions}, nil
}

func canonicalPubSnapshot() sysinfo.Snapshot {
	return sysinfo.Snapshot{
		Hostname:      "sparq-pi",
		Kernel:        "6.6.20-v8+",
		UptimeSeconds: 42,
		CPU:           sysinfo.CPUInfo{Load: [3]float64{0.1, 0.2, 0.3}, Count: 4},
		Memory:        sysinfo.MemoryInfo{TotalMB: 20, AvailableMB: 10},
		Disk:          []sysinfo.Mount{{Mount: "/", TotalMB: 100, UsedMB: 40}},
		Network:       []sysinfo.InterfaceStat{{Name: "eth0", RxBytes: 1, TxBytes: 2}},
		Thermal:       sysinfo.ThermalInfo{CPUMilliC: 40000},
	}
}

// counting is a tiny event-name counter used by subscribeCount to
// capture publisher output without spinning up an HTTP pipe.
type counting struct {
	mu   sync.Mutex
	seen map[string]int
}

func newCounting() *counting {
	return &counting{seen: map[string]int{}}
}

func (c *counting) Note(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seen[name]++
}

func (c *counting) Count(name string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.seen[name]
}

// subscribeCount installs a Client directly on the channel. We bypass
// Subscribe's HTTP path and read events out of the client queue in a
// goroutine — production always goes through http.ResponseWriter, but
// for cadence assertions this is simpler.
func subscribeCount(t *testing.T, ch *Channel, c *counting) (stop func()) {
	t.Helper()
	cl := &Client{
		channel: ch,
		queue:   make(chan Event, 256),
	}
	ch.mu.Lock()
	ch.clients[cl] = struct{}{}
	ch.mu.Unlock()

	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case ev := <-cl.queue:
				c.Note(ev.Name)
			}
		}
	}()
	return func() {
		close(done)
		ch.mu.Lock()
		delete(ch.clients, cl)
		ch.mu.Unlock()
	}
}

func TestSystemPublisher_EmitsFourEventTypes(t *testing.T) {
	hub := NewHub(nil)
	reader := &fakePubReader{snap: canonicalPubSnapshot()}
	helper := &fakePubHelper{versions: map[string]string{"mmdvmhost": "1.4.45"}}

	p := &SystemPublisher{
		Reader:      reader,
		Helper:      helper,
		Hub:         hub,
		FastTick:    20 * time.Millisecond,
		SlowTick:    50 * time.Millisecond,
		ReadTimeout: 200 * time.Millisecond,
	}

	counter := newCounting()
	stop := subscribeCount(t, hub.Channel(systemChannelName), counter)
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		_ = p.Run(ctx)
		close(runDone)
	}()

	time.Sleep(180 * time.Millisecond)
	cancel()
	<-runDone

	loadN := counter.Count(systemEventLoad)
	tempN := counter.Count(systemEventTemp)
	netN := counter.Count(systemEventNet)
	verN := counter.Count(systemEventVersion)

	if loadN < 2 || tempN < 2 || netN < 2 {
		t.Errorf("fast events should fire repeatedly; got load=%d temp=%d net=%d",
			loadN, tempN, netN)
	}
	if verN < 2 {
		t.Errorf("slow events should fire at least twice (prime + tick); got %d", verN)
	}
	if loadN <= verN {
		t.Errorf("expected fast cadence > slow cadence; load=%d version=%d", loadN, verN)
	}
}

func TestSystemPublisher_HelperDownEmptyVersions(t *testing.T) {
	hub := NewHub(nil)
	reader := &fakePubReader{snap: canonicalPubSnapshot()}
	helper := &fakePubHelper{err: errors.New("dial unix: refused")}

	p := &SystemPublisher{
		Reader:      reader,
		Helper:      helper,
		Hub:         hub,
		FastTick:    50 * time.Millisecond,
		SlowTick:    50 * time.Millisecond,
		ReadTimeout: 200 * time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		_ = p.Run(ctx)
		close(runDone)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()
	<-runDone

	// The prime publish should have emitted a version event even with
	// the helper down — the publish path must swallow the error.
	snap := hub.Channel(systemChannelName).ring.snapshot()
	var sawVersion bool
	for _, ev := range snap {
		if ev.Name == systemEventVersion {
			sawVersion = true
		}
	}
	if !sawVersion {
		t.Errorf("expected at least one %s event on helper-down path; ring=%+v",
			systemEventVersion, snap)
	}
	if reader.calls.Load() < 1 {
		t.Errorf("reader should have been called at least once; got %d", reader.calls.Load())
	}
}

func TestSystemPublisher_NilReaderIsNoOp(t *testing.T) {
	hub := NewHub(nil)
	p := &SystemPublisher{
		Hub:      hub,
		FastTick: 10 * time.Millisecond,
		SlowTick: 10 * time.Millisecond,
	}
	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		_ = p.Run(ctx)
		close(runDone)
	}()
	time.Sleep(40 * time.Millisecond)
	cancel()
	<-runDone

	snap := hub.Channel(systemChannelName).ring.snapshot()
	if len(snap) != 0 {
		t.Errorf("nil reader should publish nothing; got %d", len(snap))
	}
}

func TestSystemPublisher_NilHubReturnsImmediately(t *testing.T) {
	p := &SystemPublisher{}
	err := p.Run(context.Background())
	if err != nil {
		t.Errorf("nil hub: want nil err, got %v", err)
	}
}

func TestSystemPublisher_FastEventsOutrunSlow(t *testing.T) {
	// Ratio sanity check: when FastTick is ~6x faster than SlowTick,
	// fast events should outnumber slow events by roughly that ratio
	// (prime publish gives each side a +1 baseline, so comparisons are
	// made generous by ~2 to stay stable on slow CI hardware).
	hub := NewHub(nil)
	reader := &fakePubReader{snap: canonicalPubSnapshot()}

	p := &SystemPublisher{
		Reader:      reader,
		Hub:         hub,
		FastTick:    10 * time.Millisecond,
		SlowTick:    60 * time.Millisecond,
		ReadTimeout: 200 * time.Millisecond,
	}

	counter := newCounting()
	stop := subscribeCount(t, hub.Channel(systemChannelName), counter)
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	runDone := make(chan struct{})
	go func() {
		_ = p.Run(ctx)
		close(runDone)
	}()

	time.Sleep(200 * time.Millisecond)
	cancel()
	<-runDone

	loadN := counter.Count(systemEventLoad)
	verN := counter.Count(systemEventVersion)

	// Not asserting exact ratios — scheduler jitter on Windows CI can
	// widen the band a lot. But fast should at minimum double slow.
	if loadN < verN*2 {
		t.Errorf("fast should outnumber slow by >=2x; fast=%d slow=%d", loadN, verN)
	}
}
