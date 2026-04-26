package dstar

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/daemons/common"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// IrcddbgatewayPattern is the Go reference-time filename pattern
// ircddbgateway writes daily-rotated logs under. The legacy WPSD helper
// always pointed at the UTC-today filename and peeked at yesterday for the
// first 60 s of the day — we reuse common.DefaultLookback to match.
const IrcddbgatewayPattern = "ircddbgateway-2006-01-02.log"

// linkRE matches an outbound (Rptr/Refl) link-state entry. Copied from
// legacy inc/dstar-live-data.php's dstar_reflector_links.php preg_match.
//
//	^(.{19}).*(D[A-Za-z]*).*Type: ([A-Za-z]*).*Rptr: (.{8}).*Refl: (.{8}).*Dir: (Outgoing|Incoming)$
var linkRE = regexp.MustCompile(`^(.{19}).*(D[A-Za-z]*).*Type: ([A-Za-z]*).*Rptr: (.{8}).*Refl: (.{8}).*Dir: (Outgoing|Incoming)$`)

// unlinkRE matches ircddbgateway unlink notifications. The legacy PHP does
// not render these but the log phrasing is stable — "Unlinked from" followed
// by the reflector/user.
var unlinkRE = regexp.MustCompile(`^(.{19}).*Rptr: (.{8}).*Unlinked`)

// ParseLinkLine parses one ircddbgateway log line into a LinkState. Returns
// ok=false if the line does not match the link/unlink shapes. The returned
// AtUnix is the parsed timestamp interpreted as UTC; on parse failure we
// fall back to the caller's clock via fallback.
func ParseLinkLine(line string, fallback time.Time) (LinkState, bool, bool) {
	// Returns (state, isLink, matched).
	if m := linkRE.FindStringSubmatch(line); m != nil {
		ts := parseTS(m[1], fallback)
		return LinkState{
			Rptr:     strings.TrimSpace(m[4]),
			Refl:     strings.TrimSpace(m[5]),
			Protocol: strings.TrimSpace(m[2]),
			Type:     strings.TrimSpace(m[3]),
			Dir:      strings.TrimSpace(m[6]),
			AtUnix:   ts.Unix(),
		}, true, true
	}
	if m := unlinkRE.FindStringSubmatch(line); m != nil {
		ts := parseTS(m[1], fallback)
		return LinkState{
			Rptr:   strings.TrimSpace(m[2]),
			AtUnix: ts.Unix(),
		}, false, true
	}
	return LinkState{}, false, false
}

func parseTS(prefix string, fallback time.Time) time.Time {
	// ircddbgateway timestamps are "YYYY-MM-DD HH:MM:SS" (19 chars).
	t, err := time.Parse("2006-01-02 15:04:05", prefix)
	if err != nil {
		return fallback
	}
	return t.UTC()
}

// Publisher tails the ircddbgateway daily log and feeds LinkState events
// into an SSE channel plus the Manager. Start with Run(ctx); it returns
// when ctx is cancelled.
type Publisher struct {
	dir     string
	pattern string
	log     *slog.Logger
	clock   func() time.Time

	manager *Manager
	channel *sse.Channel

	mu    sync.Mutex
	tails map[string]*logTail
	poll  time.Duration
}

// NewPublisher builds a Publisher rooted at logsDir (typically
// /var/log/pi-star). The clock is overridable for tests.
func NewPublisher(logsDir string, mgr *Manager, ch *sse.Channel, log *slog.Logger, clock func() time.Time) *Publisher {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	return &Publisher{
		dir:     logsDir,
		pattern: IrcddbgatewayPattern,
		log:     log,
		clock:   clock,
		manager: mgr,
		channel: ch,
		tails:   map[string]*logTail{},
		poll:    500 * time.Millisecond,
	}
}

// logTail tracks one open log file.
type logTail struct {
	name    string
	path    string
	f       *os.File
	reader  *bufio.Reader
	offset  int64
	fileDay time.Time
}

// Run blocks until ctx is cancelled, publishing link-state changes to the
// channel. Unlike the MMDVMHost watcher this is a simple poll-based tail:
// ircddbgateway writes sparingly and we are fine with 500 ms latency.
func (p *Publisher) Run(ctx context.Context) error {
	if err := common.ValidatePattern(p.pattern); err != nil {
		return err
	}
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		// Non-fatal; just log and keep going so unit tests with unreal
		// paths still exit Run cleanly when ctx cancels.
		p.log.Warn("ircddbgateway logs dir ensure failed", "dir", p.dir, "err", err)
	}
	p.refreshTails(true)

	t := time.NewTicker(p.poll)
	defer t.Stop()
	roll := time.NewTicker(time.Second)
	defer roll.Stop()

	for {
		select {
		case <-ctx.Done():
			p.closeAll()
			return nil
		case <-t.C:
			p.drainAll()
		case <-roll.C:
			p.refreshTails(false)
			p.drainAll()
		}
	}
}

func (p *Publisher) refreshTails(first bool) {
	now := p.clock()
	today, yesterday, yesterdayActive := common.CurrentAndLookback(now, p.pattern, common.DefaultLookback)

	keep := map[string]bool{today: true}
	if yesterdayActive {
		keep[yesterday] = true
	}

	p.mu.Lock()
	for name := range p.tails {
		if !keep[name] {
			p.closeTailLocked(name)
		}
	}
	p.mu.Unlock()

	// On first reconcile, seek to end so we don't replay history. Later
	// reconciles always start at the beginning of newly-born files.
	mode := "start"
	if first {
		mode = "end"
	}
	p.ensureTail(today, mode)
	if yesterdayActive {
		p.ensureTail(yesterday, mode)
	}
}

func (p *Publisher) ensureTail(name, mode string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.tails[name]; ok {
		return
	}
	path := filepath.Join(p.dir, name)
	f, err := os.Open(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			p.log.Warn("open ircddbgateway log", "path", path, "err", err)
		}
		return
	}
	var offset int64
	if mode == "end" {
		offset, _ = f.Seek(0, io.SeekEnd)
	} else {
		offset, _ = f.Seek(0, io.SeekStart)
	}
	day, err := time.Parse(p.pattern, name)
	if err != nil {
		_ = f.Close()
		return
	}
	p.tails[name] = &logTail{
		name:    name,
		path:    path,
		f:       f,
		reader:  bufio.NewReader(f),
		offset:  offset,
		fileDay: day.UTC(),
	}
}

func (p *Publisher) drainAll() {
	p.mu.Lock()
	names := make([]string, 0, len(p.tails))
	for n := range p.tails {
		names = append(names, n)
	}
	p.mu.Unlock()
	for _, n := range names {
		p.drain(n)
	}
}

func (p *Publisher) drain(name string) {
	p.mu.Lock()
	t := p.tails[name]
	p.mu.Unlock()
	if t == nil {
		return
	}
	for {
		line, err := t.reader.ReadString('\n')
		if len(line) > 0 && line[len(line)-1] == '\n' {
			t.offset += int64(len(line))
			p.handleLine(strings.TrimRight(line, "\r\n"))
		}
		if err != nil {
			return
		}
	}
}

func (p *Publisher) handleLine(line string) {
	state, isLink, ok := ParseLinkLine(line, p.clock())
	if !ok {
		return
	}
	if isLink {
		if p.manager != nil {
			_, changed := p.manager.UpdateLink(state)
			if !changed {
				return
			}
		}
		if p.channel != nil {
			p.channel.Publish("dstar.link", state)
		}
		return
	}
	if p.manager != nil {
		if _, had := p.manager.ClearLink(state.Rptr); !had {
			return
		}
	}
	if p.channel != nil {
		p.channel.Publish("dstar.unlink", state)
	}
}

func (p *Publisher) closeAll() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for name := range p.tails {
		p.closeTailLocked(name)
	}
}

func (p *Publisher) closeTailLocked(name string) {
	t, ok := p.tails[name]
	if !ok {
		return
	}
	if t.f != nil {
		_ = t.f.Close()
	}
	delete(p.tails, name)
}
