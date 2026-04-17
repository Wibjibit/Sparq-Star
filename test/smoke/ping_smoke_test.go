//go:build smoke

// Package smoke holds integration tests that require real sibling binaries.
// Run with: go test -tags smoke ./test/smoke
//
// Required environment:
//   SPARQ_HELPER_BIN  — absolute path to a built sparq-helper executable.
//   SPARQ_HELPER_SOCK — optional; defaults to <TempDir>/sparq-helper.sock.
package smoke

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
)

func TestHelperPing(t *testing.T) {
	bin := os.Getenv("SPARQ_HELPER_BIN")
	if bin == "" {
		t.Skip("SPARQ_HELPER_BIN not set")
	}
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("SPARQ_HELPER_BIN %q: %v", bin, err)
	}

	sock := os.Getenv("SPARQ_HELPER_SOCK")
	if sock == "" {
		sock = filepath.Join(t.TempDir(), "sparq-helper.sock")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin, "--socket", sock)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	if err := waitForSocket(ctx, sock); err != nil {
		t.Fatalf("helper socket never appeared at %s: %v", sock, err)
	}

	c := helperclient.New(sock)
	if err := c.Ping(ctx); err != nil {
		t.Fatalf("Ping over real helper: %v", err)
	}
}

func waitForSocket(ctx context.Context, path string) error {
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}
