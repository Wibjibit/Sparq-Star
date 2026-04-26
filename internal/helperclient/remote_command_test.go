package helperclient

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// --------------------------------------------------------------------------
// ModemRemoteCommand
// --------------------------------------------------------------------------

func TestModemRemoteCommand_OK(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok": true,
			"id": req["id"],
			"result": map[string]any{
				"sent":      true,
				"reply_raw": "MMDVM 1.7.0 ...",
			},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	args := RcArgs{
		Daemon: DaemonYsfgateway,
		Port:   6073,
		Verb:   VerbYsfLinkYsf(31672),
	}
	res, err := c.ModemRemoteCommand(ctx, args)
	if err != nil {
		t.Fatalf("ModemRemoteCommand: %v", err)
	}
	if !res.Sent {
		t.Errorf("sent = false, want true")
	}
	if res.ReplyRaw != "MMDVM 1.7.0 ..." {
		t.Errorf("reply_raw = %q", res.ReplyRaw)
	}

	select {
	case req := <-fh.sawRequest:
		if req["cmd"] != "modem_remote_command" {
			t.Errorf("cmd = %v, want modem_remote_command", req["cmd"])
		}
		argsBytes, _ := json.Marshal(req["args"])
		var parsed map[string]any
		if err := json.Unmarshal(argsBytes, &parsed); err != nil {
			t.Fatalf("args remarshal: %v", err)
		}
		if parsed["daemon"] != "ysfgateway" {
			t.Errorf("daemon = %v, want ysfgateway", parsed["daemon"])
		}
		// port is a JSON number, so round-trips as float64.
		if parsed["port"] != float64(6073) {
			t.Errorf("port = %v, want 6073", parsed["port"])
		}
		verb, ok := parsed["verb"].(map[string]any)
		if !ok {
			t.Fatalf("verb missing or wrong shape: %v", parsed["verb"])
		}
		if verb["op"] != "ysf_link_ysf" {
			t.Errorf("verb.op = %v, want ysf_link_ysf", verb["op"])
		}
		if verb["arg"] != float64(31672) {
			t.Errorf("verb.arg = %v, want 31672", verb["arg"])
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper never received request")
	}
}

func TestModemRemoteCommand_StatusVerbHasNoArg(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok": true,
			"id": req["id"],
			"result": map[string]any{
				"sent":      true,
				"reply_raw": "mode: dmr",
			},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ModemRemoteCommand(ctx, RcArgs{
		Daemon: DaemonMmdvmhost,
		Port:   7642,
		Verb:   VerbMmdvmStatus(),
	})
	if err != nil {
		t.Fatalf("ModemRemoteCommand: %v", err)
	}

	select {
	case req := <-fh.sawRequest:
		argsBytes, _ := json.Marshal(req["args"])
		var parsed map[string]any
		_ = json.Unmarshal(argsBytes, &parsed)
		verb, _ := parsed["verb"].(map[string]any)
		if verb["op"] != "mmdvm_status" {
			t.Errorf("verb.op = %v, want mmdvm_status", verb["op"])
		}
		// `arg` should be omitted for no-argument verbs so the Rust serde
		// decoder accepts the tagged-union shape.
		if _, present := verb["arg"]; present {
			t.Errorf("verb.arg should be omitted for arg-less verb; got %v", verb["arg"])
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper never received request")
	}
}

func TestModemRemoteCommand_HelperReturnsError(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok":    false,
			"id":    req["id"],
			"error": "verb not allowed for daemon dmrgateway",
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ModemRemoteCommand(ctx, RcArgs{
		Daemon: DaemonDmrgateway,
		Port:   7643,
		Verb:   VerbYsfUnlink(),
	})
	if err == nil {
		t.Fatal("expected verb/daemon mismatch error")
	}
	if !strings.Contains(err.Error(), "verb not allowed") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestModemRemoteCommand_EmptyResultRejected(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{"ok": true, "id": req["id"]}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ModemRemoteCommand(ctx, RcArgs{
		Daemon: DaemonMmdvmhost,
		Port:   7642,
		Verb:   VerbMmdvmStatus(),
	})
	if err == nil {
		t.Fatal("expected empty-result error")
	}
}

// --------------------------------------------------------------------------
// ModeSwitch
// --------------------------------------------------------------------------

func TestModeSwitch_OK(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok":     true,
			"id":     req["id"],
			"result": map[string]any{"switched_to": "dmr"},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.ModeSwitch(ctx, ModeSwitchArgs{
		Mode:          ModeDmr,
		MmdvmhostPort: 7642,
	})
	if err != nil {
		t.Fatalf("ModeSwitch: %v", err)
	}
	if res.SwitchedTo != "dmr" {
		t.Errorf("switched_to = %q", res.SwitchedTo)
	}

	select {
	case req := <-fh.sawRequest:
		if req["cmd"] != "mode_switch" {
			t.Errorf("cmd = %v", req["cmd"])
		}
		argsBytes, _ := json.Marshal(req["args"])
		var parsed map[string]any
		_ = json.Unmarshal(argsBytes, &parsed)
		if parsed["mode"] != "dmr" {
			t.Errorf("mode = %v, want dmr", parsed["mode"])
		}
		if parsed["mmdvmhost_port"] != float64(7642) {
			t.Errorf("mmdvmhost_port = %v", parsed["mmdvmhost_port"])
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper never received request")
	}
}

func TestModeSwitch_HelperReturnsError(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok":    false,
			"id":    req["id"],
			"error": "remote-command port must be non-zero",
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ModeSwitch(ctx, ModeSwitchArgs{
		Mode:          ModeDmr,
		MmdvmhostPort: 0,
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "port must be non-zero") {
		t.Errorf("unexpected error: %v", err)
	}
}

// --------------------------------------------------------------------------
// ModeFlagSet
// --------------------------------------------------------------------------

func TestModeFlagSet_DmrNetDisabled_OK(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok": true,
			"id": req["id"],
			"result": map[string]any{
				"path":    "/etc/.dmr-BM_disabled",
				"present": true,
			},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	res, err := c.ModeFlagSet(ctx, ModeFlagSetArgs{
		Flag:  NewDmrNetDisabledFlag("BM"),
		Value: true,
	})
	if err != nil {
		t.Fatalf("ModeFlagSet: %v", err)
	}
	if res.Path != "/etc/.dmr-BM_disabled" {
		t.Errorf("path = %q", res.Path)
	}
	if !res.Present {
		t.Errorf("present = false, want true")
	}

	select {
	case req := <-fh.sawRequest:
		if req["cmd"] != "mode_flag_set" {
			t.Errorf("cmd = %v", req["cmd"])
		}
		argsBytes, _ := json.Marshal(req["args"])
		var parsed map[string]any
		_ = json.Unmarshal(argsBytes, &parsed)
		if parsed["value"] != true {
			t.Errorf("value = %v", parsed["value"])
		}
		flag, ok := parsed["flag"].(map[string]any)
		if !ok {
			t.Fatalf("flag missing: %v", parsed["flag"])
		}
		if flag["kind"] != "dmr_net_disabled" {
			t.Errorf("flag.kind = %v", flag["kind"])
		}
		if flag["arg"] != "BM" {
			t.Errorf("flag.arg = %v", flag["arg"])
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper never received request")
	}
}

func TestModeFlagSet_ModePaused_EncodesModeSlug(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok": true,
			"id": req["id"],
			"result": map[string]any{
				"path":    "/etc/d_star_paused",
				"present": true,
			},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ModeFlagSet(ctx, ModeFlagSetArgs{
		Flag:  NewModePausedFlag(ModeDStar),
		Value: true,
	})
	if err != nil {
		t.Fatalf("ModeFlagSet: %v", err)
	}

	select {
	case req := <-fh.sawRequest:
		argsBytes, _ := json.Marshal(req["args"])
		var parsed map[string]any
		_ = json.Unmarshal(argsBytes, &parsed)
		flag := parsed["flag"].(map[string]any)
		if flag["kind"] != "mode_paused" {
			t.Errorf("flag.kind = %v", flag["kind"])
		}
		if flag["arg"] != "d_star" {
			t.Errorf("flag.arg = %v, want d_star", flag["arg"])
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper never received request")
	}
}

func TestModeFlagSet_DstarRadio_NoArg(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok": true,
			"id": req["id"],
			"result": map[string]any{
				"path":    "/etc/dstar-radio.mmdvmhost",
				"present": true,
			},
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ModeFlagSet(ctx, ModeFlagSetArgs{
		Flag:  NewDstarRadioMmdvmhostFlag(),
		Value: true,
	})
	if err != nil {
		t.Fatalf("ModeFlagSet: %v", err)
	}

	select {
	case req := <-fh.sawRequest:
		argsBytes, _ := json.Marshal(req["args"])
		var parsed map[string]any
		_ = json.Unmarshal(argsBytes, &parsed)
		flag := parsed["flag"].(map[string]any)
		if flag["kind"] != "dstar_radio_mmdvmhost" {
			t.Errorf("flag.kind = %v", flag["kind"])
		}
		if _, present := flag["arg"]; present {
			t.Errorf("flag.arg should be omitted for unit variant; got %v", flag["arg"])
		}
	case <-time.After(time.Second):
		t.Fatal("fake helper never received request")
	}
}

func TestModeFlagSet_HelperReturnsError(t *testing.T) {
	skipIfNoUnixSocket(t)

	fh := newFakeHelper(t, func(req map[string]any) map[string]any {
		return map[string]any{
			"ok":    false,
			"id":    req["id"],
			"error": "permission denied",
		}
	})

	c := New(fh.path())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := c.ModeFlagSet(ctx, ModeFlagSetArgs{
		Flag:  NewDmrNetDisabledFlag("BM"),
		Value: false,
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("unexpected error: %v", err)
	}
}
