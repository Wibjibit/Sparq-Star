package helperclient

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeHelper accepts a single connection, reads one JSON request, and writes
// the supplied response. It stands in for the Rust helper binary so the Go
// unit tests do not depend on cargo.
type fakeHelper struct {
	t          *testing.T
	ln         net.Listener
	wg         sync.WaitGroup
	respond    func(req map[string]any) map[string]any
	sawRequest chan map[string]any
}

func newFakeHelper(t *testing.T, respond func(map[string]any) map[string]any) *fakeHelper {
	t.Helper()

	dir := t.TempDir()
	// Keep the path short — some kernels cap UDS paths at 108 bytes, and
	// macOS at 104. TempDir names are usually safe but stay defensive.
	sock := filepath.Join(dir, "helper.sock")

	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatalf("listen unix %s: %v", sock, err)
	}

	fh := &fakeHelper{
		t:          t,
		ln:         ln,
		respond:    respond,
		sawRequest: make(chan map[string]any, 1),
	}

	fh.wg.Add(1)
	go fh.serve()

	t.Cleanup(func() {
		_ = ln.Close()
		fh.wg.Wait()
		_ = os.Remove(sock)
	})

	return fh
}

func (f *fakeHelper) path() string { return f.ln.Addr().String() }

func (f *fakeHelper) serve() {
	defer f.wg.Done()
	for {
		conn, err := f.ln.Accept()
		if err != nil {
			return
		}
		f.wg.Add(1)
		go func(c net.Conn) {
			defer f.wg.Done()
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(3 * time.Second))

			r := bufio.NewReader(c)
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			var req map[string]any
			if err := json.Unmarshal(line, &req); err != nil {
				return
			}
			select {
			case f.sawRequest <- req:
			default:
			}
			resp := f.respond(req)
			out, _ := json.Marshal(resp)
			out = append(out, '\n')
			_, _ = c.Write(out)
		}(conn)
	}
}

func skipIfNoUnixSocket(t *testing.T) {
	t.Helper()
	// net.Listen("unix", ...) works on Linux, macOS, and modern Windows 10+.
	// Plan 9 is the only mainstream target that doesn't support AF_UNIX.
	if runtime.GOOS == "plan9" {
		t.Skip("AF_UNIX not supported on this platform")
	}
}

func TestPing_OK(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		id, _ := req["id"]
		return map[string]any{"ok": true, "id": id}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := c.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}

	select {
	case req := <-fh.sawRequest:
		if got, want := req["cmd"], "ping"; got != want {
			t.Errorf("cmd = %v, want %v", got, want)
		}
		if _, ok := req["id"]; !ok {
			t.Errorf("request missing id: %v", req)
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper did not observe a request")
	}
}

func TestPing_HelperReturnsError(t *testing.T) {
	skipIfNoUnixSocket(t)

	// Wire shape matches helper/src/protocol.rs `Response::Err`:
	//   {"ok":false,"id":<n>,"error":"<text>"}
	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok":    false,
			"id":    req["id"],
			"error": "unimplemented",
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := c.Ping(ctx)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if got := err.Error(); !strings.Contains(got, "unimplemented") {
		t.Errorf("error message %q should contain %q", got, "unimplemented")
	}
}

func TestPing_IDMismatch(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(_ map[string]any) map[string]any {
		return map[string]any{"ok": true, "id": 99999}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := c.Ping(ctx); err == nil {
		t.Fatal("expected id-mismatch error, got nil")
	}
}

func TestPing_NoSocket(t *testing.T) {
	c := New("")
	if err := c.Ping(context.Background()); err == nil {
		t.Fatal("expected error with empty socket path")
	}
}
