package dmr

import (
	"context"
	"log/slog"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// EventChannel is the SSE channel name used by the DMR events producer.
const EventChannel = "dmr"

// dmrgateway log lines we care about for link state. Legacy WPSD's
// getDMRnetStatus() and XLX link-status scraper match lines like:
//   "M: Opening connection to BrandMeister"
//   "M: Link to XLX950 A"
//   "M: Unlinking from XLX"
// The regexes below are intentionally permissive — we pass raw matches
// through to subscribers and let the UI decide what to render.
var (
	linkLine      = regexp.MustCompile(`(?i)link(?:ed)?\s+to\s+([A-Za-z0-9_+\-]+)(?:\s+([A-Z]))?`)
	unlinkLine    = regexp.MustCompile(`(?i)unlink(?:ed|ing)?\s+from\s+([A-Za-z0-9_+\-]+)`)
	openConn      = regexp.MustCompile(`(?i)opening connection to\s+([A-Za-z0-9_+\-]+)`)
	lostConn      = regexp.MustCompile(`(?i)(?:lost|closing) connection (?:to|from)\s+([A-Za-z0-9_+\-]+)`)
	netStatusLine = regexp.MustCompile(`(?i)^M:\s+\d{4}-\d{2}-\d{2}.*(DMR|XLX|TGIF|BM|BrandMeister|FreeDMR)`)
)

// EventProducer drives periodic status polls and log-tail parsing into the
// dmr SSE channel. One EventProducer per process; Run blocks until ctx is
// cancelled.
type EventProducer struct {
	mgr     *Manager
	channel *sse.Channel
	logsDir string
	log     *slog.Logger

	pollInterval time.Duration
}

// NewEventProducer wires a producer to the shared dmr channel.
func NewEventProducer(deps modes.Deps, mgr *Manager) *EventProducer {
	var ch *sse.Channel
	if deps.SSE != nil {
		ch = deps.SSE.Channel(EventChannel)
	}
	log := deps.Log
	if log == nil {
		log = slog.Default()
	}
	return &EventProducer{
		mgr:          mgr,
		channel:      ch,
		logsDir:      deps.LogsDir,
		log:          log,
		pollInterval: 3 * time.Second,
	}
}

// Run blocks until ctx is cancelled, publishing `status` frames every 3s
// (from ModemRemoteCommand DmrStatus) and `link`/`unlink` frames derived
// from DMRGateway log lines.
//
// Log tailing is intentionally simple — the mmdvmhost.Watcher-style
// fsnotify plumbing lives one level up and is wired in by a later phase;
// here we poll the most recently modified DMRGateway-*.log file and emit
// one event per matching new line.
func (p *EventProducer) Run(ctx context.Context) {
	if p.channel == nil {
		return
	}

	statusTick := time.NewTicker(p.pollInterval)
	defer statusTick.Stop()

	logTick := time.NewTicker(500 * time.Millisecond)
	defer logTick.Stop()

	var lastPath string
	var lastSize int64

	for {
		select {
		case <-ctx.Done():
			return
		case <-statusTick.C:
			p.pollStatus(ctx)
		case <-logTick.C:
			lastPath, lastSize = p.pollLog(lastPath, lastSize)
		}
	}
}

// pollStatus RPCs DmrStatus and publishes a status frame.
func (p *EventProducer) pollStatus(ctx context.Context) {
	if p.mgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	raw, err := p.mgr.Status(ctx)
	if err != nil {
		p.channel.Publish("status", map[string]any{"error": err.Error()})
		return
	}
	p.channel.Publish("status", map[string]any{"raw": raw})
}

// pollLog peeks at the latest DMRGateway-*.log file in logsDir, reads any
// new bytes, and publishes a frame per matched line. The return values
// thread lastPath / lastSize for the next tick.
func (p *EventProducer) pollLog(lastPath string, lastSize int64) (string, int64) {
	if p.logsDir == "" {
		return lastPath, lastSize
	}
	matches, _ := filepath.Glob(filepath.Join(p.logsDir, "DMRGateway-*.log"))
	if len(matches) == 0 {
		return lastPath, lastSize
	}
	// Pick the lexically-latest file; YYYY-MM-DD means lexical order ==
	// chronological order.
	newest := matches[0]
	for _, m := range matches[1:] {
		if filepath.Base(m) > filepath.Base(newest) {
			newest = m
		}
	}
	if newest != lastPath {
		// Rotated. Start from the end of the new file.
		lastPath = newest
		if info, err := statFile(newest); err == nil {
			lastSize = info
		} else {
			lastSize = 0
		}
		return lastPath, lastSize
	}
	data, newSize, err := readTail(newest, lastSize)
	if err != nil || newSize == lastSize {
		return lastPath, newSize
	}
	for _, line := range strings.Split(string(data), "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" {
			continue
		}
		p.emitLine(trim)
	}
	return lastPath, newSize
}

// emitLine inspects one raw log line and publishes any derived events.
func (p *EventProducer) emitLine(line string) {
	if m := linkLine.FindStringSubmatch(line); m != nil {
		p.channel.Publish("link", map[string]any{
			"target": m[1],
			"module": m[2],
			"raw":    line,
		})
		return
	}
	if m := unlinkLine.FindStringSubmatch(line); m != nil {
		p.channel.Publish("unlink", map[string]any{
			"target": m[1],
			"raw":    line,
		})
		return
	}
	if m := openConn.FindStringSubmatch(line); m != nil {
		p.channel.Publish("connecting", map[string]any{
			"target": m[1],
			"raw":    line,
		})
		return
	}
	if m := lostConn.FindStringSubmatch(line); m != nil {
		p.channel.Publish("disconnect", map[string]any{
			"target": m[1],
			"raw":    line,
		})
		return
	}
	if netStatusLine.MatchString(line) {
		p.channel.Publish("log", map[string]any{"raw": line})
	}
}
