package ysf

import (
	"bufio"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/daemons/common"
	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/fsnotify/fsnotify"
)

// ysfLogPattern is the Go reference-time filename pattern YSFGateway uses
// for its daily-rotated log file in /var/log/pi-star.
const ysfLogPattern = "YSFGateway-2006-01-02.log"

// linkedRE matches "Linked to <name>" in YSFGateway logs, e.g.
//
//	M: 2022-01-02 13:30:04.841 Linked to FCS002-90
//	M: 2022-01-02 13:30:04.841 Linked to GB SOUTH WEST
//
// We intentionally reject "Linked to MMDVM" (that's the modem side, not the
// reflector side).
var linkedRE = regexp.MustCompile(`Linked to (?P<target>.+?)\s*$`)

// unlinkedRE matches "Unlinked from ..." or explicit "Not linked" lines.
var unlinkedRE = regexp.MustCompile(`(Unlinked from|Not linked)`)

// runEventProducer is the background goroutine Register kicks off. It does
// two things on the deps.SSE "ysf" channel:
//
//  1. Tails <LogsDir>/YSFGateway-YYYY-MM-DD.log via fsnotify and publishes
//     ysf.link / ysf.unlink frames when the reflector state changes.
//  2. Emits a ysf.heartbeat frame every 3 s so slow clients can detect
//     channel liveness and re-sync if they missed frames.
//
// The producer tolerates a missing LogsDir, a missing log file, and a nil
// helper. It exits cleanly on ctx.Done().
func runEventProducer(ctx context.Context, deps modes.Deps, log *slog.Logger) {
	if deps.SSE == nil {
		return
	}
	ch := deps.SSE.Channel("ysf")

	// Heartbeat ticker runs independently of the log tail so the channel
	// produces frames even on an idle hotspot.
	hb := time.NewTicker(3 * time.Second)
	defer hb.Stop()

	// Best-effort log tail. fsnotify may fail on unusual filesystems; if so
	// we log and proceed with heartbeat-only output.
	var fsw *fsnotify.Watcher
	logsDir := deps.LogsDir
	if logsDir != "" {
		w, err := fsnotify.NewWatcher()
		if err == nil {
			if mkerr := os.MkdirAll(logsDir, 0o755); mkerr == nil {
				if addErr := w.Add(logsDir); addErr == nil {
					fsw = w
				} else {
					log.Warn("ysf: watch dir failed", "dir", logsDir, "err", addErr)
					_ = w.Close()
				}
			}
		} else {
			log.Warn("ysf: fsnotify init failed", "err", err)
		}
	}
	if fsw != nil {
		defer fsw.Close()
	}

	state := &tailState{}
	// Seed the tail on the current day's file at end-of-file so we don't
	// replay the entire day on startup.
	state.reopen(logsDir, time.Now(), log)

	rollover := time.NewTicker(1 * time.Second)
	defer rollover.Stop()

	var fsEvents <-chan fsnotify.Event
	var fsErrors <-chan error
	if fsw != nil {
		fsEvents = fsw.Events
		fsErrors = fsw.Errors
	}

	for {
		select {
		case <-ctx.Done():
			state.close()
			return
		case <-hb.C:
			ch.Publish("ysf.heartbeat", map[string]any{"ts": time.Now().UTC().Unix()})
		case <-rollover.C:
			state.reopenIfDayChanged(logsDir, time.Now(), log)
			publishNewLines(state, ch)
		case ev, ok := <-fsEvents:
			if !ok {
				fsEvents = nil
				continue
			}
			state.onFSEvent(ev, logsDir, log)
			publishNewLines(state, ch)
		case err, ok := <-fsErrors:
			if !ok {
				fsErrors = nil
				continue
			}
			if err != nil {
				log.Warn("ysf: fsnotify error", "err", err)
			}
		}
	}
}

// tailState owns the currently-open YSFGateway log file and its read
// offset. It is mutated only from runEventProducer's single goroutine, so
// no synchronisation is required.
type tailState struct {
	file   *os.File
	reader *bufio.Reader
	name   string
	day    time.Time
}

func (t *tailState) close() {
	if t.file != nil {
		_ = t.file.Close()
	}
	t.file = nil
	t.reader = nil
	t.name = ""
}

// reopen closes any current tail and opens the file for `now`, seeking to
// end-of-file so historical lines are not replayed.
func (t *tailState) reopen(dir string, now time.Time, log *slog.Logger) {
	t.close()
	if dir == "" {
		return
	}
	name := common.FilenameForDay(ysfLogPattern, now)
	path := filepath.Join(dir, name)
	f, err := os.Open(path)
	if err != nil {
		return
	}
	if _, err := f.Seek(0, 2); err != nil { // 2 = io.SeekEnd
		log.Warn("ysf: seek end failed", "path", path, "err", err)
		_ = f.Close()
		return
	}
	t.file = f
	t.reader = bufio.NewReader(f)
	t.name = name
	t.day = common.UTCDay(now)
}

// reopenIfDayChanged handles UTC-midnight log rotation. The watcher package
// has a more thorough implementation; here we keep things simple — if the
// expected filename for `now` no longer matches, drop the old tail and
// start the new day's file from its beginning (new file = zero history).
func (t *tailState) reopenIfDayChanged(dir string, now time.Time, log *slog.Logger) {
	expected := common.FilenameForDay(ysfLogPattern, now)
	if t.name == expected && t.file != nil {
		return
	}
	t.close()
	if dir == "" {
		return
	}
	path := filepath.Join(dir, expected)
	f, err := os.Open(path)
	if err != nil {
		return
	}
	t.file = f
	t.reader = bufio.NewReader(f)
	t.name = expected
	t.day = common.UTCDay(now)
	_ = log
}

// onFSEvent reacts to an fsnotify event on dir. Create/Write events make
// sure the expected file is open; Remove/Rename drops the tail so the next
// tick reopens cleanly.
func (t *tailState) onFSEvent(ev fsnotify.Event, dir string, log *slog.Logger) {
	base := filepath.Base(ev.Name)
	expected := common.FilenameForDay(ysfLogPattern, time.Now())
	if base != expected {
		return
	}
	switch {
	case ev.Op.Has(fsnotify.Create):
		t.close()
		if f, err := os.Open(ev.Name); err == nil {
			t.file = f
			t.reader = bufio.NewReader(f)
			t.name = base
			t.day = common.UTCDay(time.Now())
		}
	case ev.Op.Has(fsnotify.Remove), ev.Op.Has(fsnotify.Rename):
		t.close()
	default:
		if t.file == nil {
			if f, err := os.Open(ev.Name); err == nil {
				t.file = f
				t.reader = bufio.NewReader(f)
				t.name = base
				t.day = common.UTCDay(time.Now())
			}
		}
	}
	_ = log
}

// publishNewLines drains any complete lines pending on the tail and emits
// one SSE frame per recognised link/unlink event. Unrecognised lines are
// ignored so the YSF channel stays low-traffic.
func publishNewLines(t *tailState, ch publisher) {
	if t == nil || t.reader == nil {
		return
	}
	for {
		line, err := t.reader.ReadString('\n')
		if line != "" && strings.HasSuffix(line, "\n") {
			parseAndPublish(strings.TrimRight(line, "\r\n"), ch)
		}
		if err != nil {
			return
		}
	}
}

// publisher is the bit of sse.Channel publishNewLines needs. Split out so
// tests can inject a recorder.
type publisher interface {
	Publish(name string, data any) int64
}

// parseAndPublish dispatches one trimmed log line to a link/unlink frame
// on ch, or drops it on the floor. Exported (lowercase) for events_test.go
// to call directly.
func parseAndPublish(line string, ch publisher) {
	// Skip the MMDVM link lines and empty content. YSFGateway writes both
	// "Linked to MMDVM" (modem link) and "Linked to <reflector>" lines.
	if strings.Contains(line, "Linked to MMDVM") {
		return
	}
	if unlinkedRE.MatchString(line) {
		ch.Publish("ysf.unlink", map[string]any{"raw": line})
		return
	}
	if m := linkedRE.FindStringSubmatch(line); m != nil {
		target := strings.TrimSpace(m[1])
		if target == "" {
			return
		}
		ch.Publish("ysf.link", map[string]any{
			"target": target,
			"raw":    line,
		})
	}
}
