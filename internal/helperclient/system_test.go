package helperclient

import (
	"context"
	"strings"
	"testing"
	"time"
)

// --------------------------------------------------------------------------
// SystemInfo
// --------------------------------------------------------------------------

func TestSystemInfo_OK(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		// Ensure the request is arg-less.
		if args, present := req["args"]; present && args != nil {
			t.Errorf("system_info request should carry no args; got %v", args)
		}
		return map[string]any{
			"ok": true,
			"id": req["id"],
			"result": map[string]any{
				"versions": map[string]any{
					"mmdvmhost":  "1.4.45",
					"dmrgateway": "20240101",
					"ysfgateway": "unknown",
				},
			},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.SystemInfo(ctx)
	if err != nil {
		t.Fatalf("SystemInfo: %v", err)
	}
	if res == nil {
		t.Fatal("SystemInfo: nil result")
	}
	if got, want := res.Versions["mmdvmhost"], "1.4.45"; got != want {
		t.Errorf("versions[mmdvmhost] = %q, want %q", got, want)
	}
	if got, want := res.Versions["dmrgateway"], "20240101"; got != want {
		t.Errorf("versions[dmrgateway] = %q, want %q", got, want)
	}
	if got, want := res.Versions["ysfgateway"], "unknown"; got != want {
		t.Errorf("versions[ysfgateway] = %q, want %q", got, want)
	}

	select {
	case req := <-fh.sawRequest:
		if req["cmd"] != "system_info" {
			t.Errorf("cmd = %v, want system_info", req["cmd"])
		}
		if _, ok := req["id"]; !ok {
			t.Errorf("request missing id: %v", req)
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper never received request")
	}
}

func TestSystemInfo_HelperReturnsError(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok":    false,
			"id":    req["id"],
			"error": "system_info serialise: boom",
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.SystemInfo(ctx)
	if err == nil {
		t.Fatal("expected error envelope to propagate")
	}
	if !strings.Contains(err.Error(), "system_info serialise") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSystemInfo_EmptyResultRejected(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{"ok": true, "id": req["id"]}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.SystemInfo(ctx)
	if err == nil {
		t.Fatal("expected empty-result error")
	}
	if !strings.Contains(err.Error(), "empty result") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSystemInfo_IDMismatch(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(_ map[string]any) map[string]any {
		return map[string]any{
			"ok":     true,
			"id":     99999,
			"result": map[string]any{"versions": map[string]any{}},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.SystemInfo(ctx)
	if err == nil {
		t.Fatal("expected id mismatch error")
	}
	if !strings.Contains(err.Error(), "id mismatch") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSystemInfo_NilVersionsMapDefaultsToEmpty(t *testing.T) {
	skipIfNoUnixSocket(t)

	// Helper sends `{"versions": null}` — the client should materialise an
	// empty map rather than handing back a nil that callers then crash on.
	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok":     true,
			"id":     req["id"],
			"result": map[string]any{"versions": nil},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.SystemInfo(ctx)
	if err != nil {
		t.Fatalf("SystemInfo: %v", err)
	}
	if res.Versions == nil {
		t.Errorf("Versions should be non-nil empty map")
	}
	if len(res.Versions) != 0 {
		t.Errorf("Versions should be empty, got %v", res.Versions)
	}
}
