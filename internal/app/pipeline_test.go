package app

import (
	"bufio"
	"context"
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

// TestPipelineEndToEnd feeds a synthetic MMDVM log line through the whole
// fsnotify -> parser -> repo -> hub chain and asserts an SSE subscriber
// receives the resulting call.started and call.ended JSON frames.
func TestPipelineEndToEnd(t *testing.T) {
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

	watcher := mmdvmhost.NewWatcher(logDir, log, nil)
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

	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	rec := &streamingRecorder{ResponseRecorder: httptest.NewRecorder(), pw: pw}
	rdr := bufio.NewReader(pr)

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

	// Give the watcher goroutine a beat to finish fsnotify.Add on the dir.
	time.Sleep(200 * time.Millisecond)

	day := time.Now().UTC().Format("2006-01-02")
	logPath := filepath.Join(logDir, "MMDVM-"+day+".log")

	f, err := os.Create(logPath)
	if err != nil {
		t.Fatalf("create log: %v", err)
	}
	ts := time.Now().UTC().Format("2006-01-02 15:04:05.000")
	tsEnd := time.Now().UTC().Add(2 * time.Second).Format("2006-01-02 15:04:05.000")
	_, _ = f.WriteString("M: " + ts + " DMR Slot 1, received RF voice header from 3101234 to TG 91\n")
	_ = f.Sync()

	frame := readUntil(t, rdr, "event: call.started", 5*time.Second)
	if !strings.Contains(frame, `"mode":"DMR"`) {
		t.Errorf("call.started missing mode=DMR: %q", frame)
	}
	if !strings.Contains(frame, `"src":"3101234"`) {
		t.Errorf("call.started missing src: %q", frame)
	}

	_, _ = f.WriteString("M: " + tsEnd + " DMR Slot 1, received RF end of voice transmission, 2.0 seconds, BER: 0.2%\n")
	_ = f.Sync()
	_ = f.Close()

	endFrame := readUntil(t, rdr, "event: call.ended", 5*time.Second)
	if !strings.Contains(endFrame, `"duration_ms":2000`) {
		t.Errorf("call.ended missing duration 2000ms: %q", endFrame)
	}

	subCancel()
	cancel()
	wg.Wait()
}

type streamingRecorder struct {
	*httptest.ResponseRecorder
	pw *io.PipeWriter
}

func (s *streamingRecorder) Write(p []byte) (int, error) { return s.pw.Write(p) }
func (s *streamingRecorder) Flush()                      {}

func readFrameUntilBlank(t *testing.T, r *bufio.Reader, timeout time.Duration) string {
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
		t.Fatalf("read frame: %v", err)
	case <-time.After(timeout):
		t.Fatalf("read frame: timed out after %s", timeout)
	}
	return ""
}

func readUntil(t *testing.T, r *bufio.Reader, needle string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}
		frame := readFrameUntilBlank(t, r, remaining)
		if strings.Contains(frame, needle) {
			return frame
		}
	}
	t.Fatalf("never saw %q within %s", needle, timeout)
	return ""
}
