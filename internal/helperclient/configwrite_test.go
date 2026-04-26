package helperclient

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestConfigWrite_OK(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		result := map[string]any{
			"applied":   true,
			"restarted": []any{"mmdvmhost", "dmrgateway"},
			"audit_ids": []any{int64(111), int64(222)},
		}
		return map[string]any{"ok": true, "id": req["id"], "result": result}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	args := ConfigWriteArgs{
		Writes: []ConfigWriteEntry{
			{Target: "mmdvmhost", INI: "[General]\nCallsign=W1AW\n", Restart: "daemon"},
			{Target: "dmrgateway", INI: "[General]\nID=1\n", Restart: "none"},
		},
		RequestID: "abc-123",
	}
	res, err := c.ConfigWrite(ctx, args)
	if err != nil {
		t.Fatalf("ConfigWrite: %v", err)
	}
	if !res.Applied {
		t.Errorf("applied = false, want true")
	}
	if len(res.Restarted) != 2 || res.Restarted[0] != "mmdvmhost" {
		t.Errorf("restarted = %v", res.Restarted)
	}
	if len(res.AuditIDs) != 2 || res.AuditIDs[1] != 222 {
		t.Errorf("audit_ids = %v", res.AuditIDs)
	}

	select {
	case req := <-fh.sawRequest:
		if req["cmd"] != "config_write" {
			t.Errorf("cmd = %v", req["cmd"])
		}
		rawArgs, ok := req["args"]
		if !ok {
			t.Fatalf("request missing args: %v", req)
		}
		// Round-trip the args map to verify structure.
		argsBytes, _ := json.Marshal(rawArgs)
		var parsed map[string]any
		if err := json.Unmarshal(argsBytes, &parsed); err != nil {
			t.Fatalf("args remarshal: %v", err)
		}
		if parsed["request_id"] != "abc-123" {
			t.Errorf("request_id = %v", parsed["request_id"])
		}
		writes, ok := parsed["writes"].([]any)
		if !ok || len(writes) != 2 {
			t.Errorf("writes = %v", parsed["writes"])
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper never received request")
	}
}

func TestConfigWrite_HelperReturnsError(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok":    false,
			"id":    req["id"],
			"error": "unknown target: nope",
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ConfigWrite(ctx, ConfigWriteArgs{
		Writes:    []ConfigWriteEntry{{Target: "nope", INI: "", Restart: "none"}},
		RequestID: "x",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "unknown target") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestConfigWrite_HelperReturnsNullResponse(t *testing.T) {
	skipIfNoUnixSocket(t)

	// Simulates a misbehaving helper: writes literal `null` instead of a
	// response object. The client should surface this as an error rather
	// than silently succeed.
	fh := newFakeHelper(t, func(_ map[string]any) map[string]any {
		return nil
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ConfigWrite(ctx, ConfigWriteArgs{
		Writes:    []ConfigWriteEntry{{Target: "mmdvmhost", INI: "", Restart: "none"}},
		RequestID: "x",
	})
	if err == nil {
		t.Fatal("expected connection-drop error")
	}
}

func TestConfigWrite_MalformedResponse(t *testing.T) {
	skipIfNoUnixSocket(t)

	// The fake helper framework writes whatever our respond func returns as
	// JSON; we return a shape that isn't our expected result object.
	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		// OK but result isn't an object our code can decode into
		// ConfigWriteResult — emit an obviously wrong result.
		return map[string]any{
			"ok":     true,
			"id":     req["id"],
			"result": "not-an-object",
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ConfigWrite(ctx, ConfigWriteArgs{
		Writes:    []ConfigWriteEntry{{Target: "mmdvmhost", INI: "", Restart: "none"}},
		RequestID: "x",
	})
	if err == nil {
		t.Fatal("expected decode error")
	}
}
