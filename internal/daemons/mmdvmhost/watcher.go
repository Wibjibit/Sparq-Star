// Package mmdvmhost hosts the live-log pipeline for MMDVMHost's daily-rotated
// text logs. The Watcher published here is responsible for two things only:
// detect new-line writes to the active log file(s) and forward each raw line
// as a LineEvent. Timestamp parsing, callsign regexing, and SQLite writes
// live downstream in log_parser.go and the ingest hub.
//
// Log rotation happens at UTC midnight. MMDVMHost writes the next-day file
// the instant a line arrives after 00:00:00 UTC, but under heavy load a
// terminator line for a call that began at 23:59:59 can still land on the
// previous day's file in the first ~60 s of the new day. The legacy WPSD
// helper hard-coded that in a 86340-second window (`86400 - 60`); we do the
// same via internal/daemons/common.DefaultLookback and keep tailing the old
// file until the window expires.
package mmdvmhost

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/daemons/common"
	"github.com/fsnotify/fsnotify"
)

// DefaultPattern is the Go reference-time filename pattern MMDVMHost writes.
// Producing an actual filename is a common.FilenameForDay(DefaultPattern, day)
// call.
const DefaultPattern = "MMDVM-2006-01-02.log"

// LineEvent is the unit the parser consumes. It is deliberately small:
// timestamp parsing is the parser's responsibility, so TS is set to the wall
// clock at the moment the watcher read the line, not the timestamp inside
// the log line itself. FileDay is the UTC day the producing file name
// encodes, so the parser can disambiguate "yesterday tailing" lines from
// "today tailing" lines without re-parsing the path.
type LineEvent struct {
	Line       string
	FileDay    time.Time
	ByteOffset int64
	TS         time.Time
}

// Watcher tails MMDVM-YYYY-MM-DD.log files in a directory, publishing one
// LineEvent per complete line to the channel passed to Run. It is safe to
// construct with the default options; pass Options only to override the
// filename pattern (tests) or the lookback window.
type Watcher struct {
	dir      string
	pattern  string
	lookback time.Duration
	log      *slog.Logger
	clock    func() time.Time

	// pollInterval is how often, in the absence of fsnotify WRITE events,
	// the watcher re-reads the current tail. fsnotify on Windows does not
	// deliver a WRITE event for every append, so a short poll prevents us
	// from starving the parser. Zero disables polling.
	pollInterval time.Duration

	mu      sync.Mutex
	tails   map[string]*tail
	started bool
}

// Option customises a Watcher at construction. Use the helpers rather than
// poking fields directly so future additions stay additive.
type Option func(*Watcher)

// WithPattern overrides the Go reference-time filename pattern. The default
// is DefaultPattern. The pattern must contain date tokens — see
// common.ValidatePattern.
func WithPattern(p string) Option { return func(w *Watcher) { w.pattern = p } }

// WithLookback overrides the yesterday-tail window. The default is
// common.DefaultLookback (60 s). A zero or negative value disables the
// look-back entirely.
func WithLookback(d time.Duration) Option { return func(w *Watcher) { w.lookback = d } }

// WithPollInterval overrides the fallback tail-poll cadence. The default
// (250 ms) exists because the fsnotify Windows backend coalesces WRITE
// events. On Linux, where WRITE events arrive reliably, callers may pass
// zero to rely purely on fsnotify.
func WithPollInterval(d time.Duration) Option { return func(w *Watcher) { w.pollInterval = d } }

// NewWatcher builds a Watcher rooted at dir. If log is nil, a no-op logger is
// used. If clock is nil, time.Now.UTC is used; tests should pass a fake
// clock so midnight transitions stay deterministic.
func NewWatcher(dir string, log *slog.Logger, clock func() time.Time, opts ...Option) *Watcher {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	w := &Watcher{
		dir:          dir,
		pattern:      DefaultPattern,
		lookback:     common.DefaultLookback,
		log:          log,
		clock:        clock,
		pollInterval: 250 * time.Millisecond,
		tails:        map[string]*tail{},
	}
	for _, o := range opts {
		o(w)
	}
	return w
}

// tail tracks a single open log file's byte offset and FileDay.
type tail struct {
	name    string
	path    string
	f       *os.File
	reader  *bufio.Reader
	offset  int64
	fileDay time.Time
}

// Run blocks until ctx is cancelled, forwarding LineEvents to out. It never
// closes out (the caller owns the channel). An error is returned when the
// fsnotify subsystem itself fails to start.
func (w *Watcher) Run(ctx context.Context, out chan<- LineEvent) error {
	if out == nil {
		return errors.New("mmdvmhost: Run out channel is nil")
	}
	if err := common.ValidatePattern(w.pattern); err != nil {
		return err
	}
	if err := os.MkdirAll(w.dir, 0o755); err != nil {
		return fmt.Errorf("mmdvmhost: ensure dir %s: %w", w.dir, err)
	}

	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("mmdvmhost: fsnotify: %w", err)
	}
	defer fsw.Close()

	if err := fsw.Add(w.dir); err != nil {
		return fmt.Errorf("mmdvmhost: watch %s: %w", w.dir, err)
	}

	w.refreshTails(ctx, out)

	var pollC <-chan time.Time
	if w.pollInterval > 0 {
		t := time.NewTicker(w.pollInterval)
		defer t.Stop()
		pollC = t.C
	}

	// A 1 s rollover ticker drives the yesterday-tail eviction even when
	// no fsnotify events are arriving. This also catches the (unlikely)
	// case where MMDVMHost creates the next-day file before a CREATE event
	// reaches the watcher goroutine.
	rolloverT := time.NewTicker(time.Second)
	defer rolloverT.Stop()

	for {
		select {
		case <-ctx.Done():
			w.closeAll()
			return nil
		case ev, ok := <-fsw.Events:
			if !ok {
				w.closeAll()
				return nil
			}
			w.onFSEvent(ctx, ev, out)
		case err, ok := <-fsw.Errors:
			if !ok {
				w.closeAll()
				return nil
			}
			if err != nil {
				w.log.Warn("fsnotify error", "err", err)
			}
		case <-pollC:
			w.drainAll(out)
		case <-rolloverT.C:
			w.refreshTails(ctx, out)
		}
	}
}

func (w *Watcher) onFSEvent(ctx context.Context, ev fsnotify.Event, out chan<- LineEvent) {
	base := filepath.Base(ev.Name)
	now := w.clock()
	today, yesterday, yesterdayActive := common.CurrentAndLookback(now, w.pattern, w.lookback)
	// Ignore unrelated files in the same dir. A typical /var/log/pi-star
	// holds ~20 daemon logs; only MMDVM-* concerns this watcher.
	if base != today && !(yesterdayActive && base == yesterday) {
		return
	}

	switch {
	case ev.Op.Has(fsnotify.Create):
		// A brand-new file: its entire content is "new" content, so we
		// seek to the start rather than the end.
		w.ensureTailFrom(base, seekStart)
		w.drain(base, out)
	case ev.Op.Has(fsnotify.Write):
		// For an already-open tail, ensureTailFrom is a no-op. If we
		// somehow missed the CREATE (rare), opening at start is still
		// the correct behaviour.
		w.ensureTailFrom(base, seekStart)
		w.drain(base, out)
	case ev.Op.Has(fsnotify.Remove), ev.Op.Has(fsnotify.Rename):
		w.dropTail(base)
	}
	_ = ctx
}

// seekMode selects where to position the file on first open. seekEnd is used
// for files that already existed when the watcher started so we don't replay
// historical lines; seekStart is used for files born during the watcher's
// lifetime (CREATE events) where every byte is genuinely new.
type seekMode int

const (
	seekEnd seekMode = iota
	seekStart
)

// refreshTails reconciles the set of open files with the filenames the clock
// says we should be tailing. Called on startup and every 1 s by the rollover
// ticker.
func (w *Watcher) refreshTails(ctx context.Context, out chan<- LineEvent) {
	now := w.clock()
	today, yesterday, yesterdayActive := common.CurrentAndLookback(now, w.pattern, w.lookback)

	keep := map[string]bool{today: true}
	if yesterdayActive {
		keep[yesterday] = true
	}

	w.mu.Lock()
	for name := range w.tails {
		if !keep[name] {
			w.closeTailLocked(name)
		}
	}
	w.mu.Unlock()

	// On the very first reconcile we are tailing files that existed
	// before the process started, so seek past their history. Anything
	// discovered on a later reconcile has either come into being during
	// our lifetime (so every byte is new) or we somehow missed a CREATE
	// event and the safer default is "read from the start" rather than
	// silently drop the window.
	w.mu.Lock()
	first := !w.started
	w.started = true
	w.mu.Unlock()
	mode := seekStart
	if first {
		mode = seekEnd
	}

	w.ensureTailFrom(today, mode)
	if yesterdayActive {
		w.ensureTailFrom(yesterday, mode)
	}
	_ = ctx
}

// ensureTailFrom opens `name` for reading at the chosen position and records
// a tail entry, unless one already exists for that name.
func (w *Watcher) ensureTailFrom(name string, mode seekMode) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, ok := w.tails[name]; ok {
		return
	}
	path := filepath.Join(w.dir, name)
	f, err := os.Open(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			w.log.Warn("open log", "path", path, "err", err)
		}
		return
	}
	var offset int64
	switch mode {
	case seekEnd:
		offset, err = f.Seek(0, io.SeekEnd)
	case seekStart:
		offset, err = f.Seek(0, io.SeekStart)
	}
	if err != nil {
		_ = f.Close()
		w.log.Warn("seek log", "path", path, "err", err)
		return
	}
	day, err := time.Parse(w.pattern, name)
	if err != nil {
		_ = f.Close()
		w.log.Warn("parse filename day", "name", name, "err", err)
		return
	}
	w.tails[name] = &tail{
		name:    name,
		path:    path,
		f:       f,
		reader:  bufio.NewReader(f),
		offset:  offset,
		fileDay: day.UTC(),
	}
	w.log.Debug("tail opened", "path", path, "offset", offset, "mode", mode)
}

func (w *Watcher) dropTail(name string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closeTailLocked(name)
}

// closeTailLocked must be called with w.mu held.
func (w *Watcher) closeTailLocked(name string) {
	t, ok := w.tails[name]
	if !ok {
		return
	}
	if t.f != nil {
		_ = t.f.Close()
	}
	delete(w.tails, name)
	w.log.Debug("tail closed", "path", t.path)
}

func (w *Watcher) closeAll() {
	w.mu.Lock()
	defer w.mu.Unlock()
	for name := range w.tails {
		w.closeTailLocked(name)
	}
}

func (w *Watcher) drainAll(out chan<- LineEvent) {
	w.mu.Lock()
	names := make([]string, 0, len(w.tails))
	for n := range w.tails {
		names = append(names, n)
	}
	w.mu.Unlock()
	for _, n := range names {
		w.drain(n, out)
	}
}

// drain reads every complete line pending on `name`'s tail and forwards it.
// An incomplete trailing line (no newline yet) is left in the bufio.Reader
// for the next drain.
func (w *Watcher) drain(name string, out chan<- LineEvent) {
	w.mu.Lock()
	t := w.tails[name]
	w.mu.Unlock()
	if t == nil {
		return
	}

	for {
		line, err := t.reader.ReadString('\n')
		if len(line) > 0 {
			// Strip the trailing newline(s). We keep the rest verbatim —
			// the parser is allowed to see leading whitespace etc.
			trimmed := line
			for len(trimmed) > 0 && (trimmed[len(trimmed)-1] == '\n' || trimmed[len(trimmed)-1] == '\r') {
				trimmed = trimmed[:len(trimmed)-1]
			}
			// Only forward complete lines (ReadString returned the
			// terminator). Partial reads at EOF keep their contents in
			// the bufio buffer for next time, but ReadString returns
			// them along with io.EOF — we must not forward those.
			if len(line) > 0 && line[len(line)-1] == '\n' {
				t.offset += int64(len(line))
				out <- LineEvent{
					Line:       trimmed,
					FileDay:    t.fileDay,
					ByteOffset: t.offset,
					TS:         w.clock(),
				}
			} else if errors.Is(err, io.EOF) {
				// Put the partial back. bufio.Reader has no Unread for
				// arbitrary strings, so we reopen at the recorded offset
				// on the next drain. That is simpler than maintaining a
				// local byte buffer and is correct because partial lines
				// on EOF are rare.
				w.rewindPartial(t, line)
				return
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			w.log.Warn("read log", "path", t.path, "err", err)
			return
		}
	}
}

// rewindPartial re-seeks the file descriptor to the offset before the
// partial line so the next drain reads it again once more bytes arrive.
func (w *Watcher) rewindPartial(t *tail, partial string) {
	if len(partial) == 0 {
		return
	}
	_, err := t.f.Seek(t.offset, io.SeekStart)
	if err != nil {
		w.log.Warn("rewind log", "path", t.path, "err", err)
		return
	}
	t.reader.Reset(t.f)
}
