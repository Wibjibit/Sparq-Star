package dstar

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/helperclient"
)

type fakeHelper struct {
	setCalled bool
	last      helperclient.ModeFlagSetArgs
	err       error
}

func (f *fakeHelper) ModeFlagSet(_ context.Context, args helperclient.ModeFlagSetArgs) (*helperclient.ModeFlagSetResult, error) {
	f.setCalled = true
	f.last = args
	if f.err != nil {
		return nil, f.err
	}
	return &helperclient.ModeFlagSetResult{Path: "/etc/dstar-radio.mmdvmhost", Present: args.Value}, nil
}

func TestManager_EnableDisable_UsesDstarRadioFlag(t *testing.T) {
	h := &fakeHelper{}
	m := NewManager(h)
	if err := m.Enable(context.Background()); err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if !h.setCalled {
		t.Fatal("expected ModeFlagSet call")
	}
	if h.last.Flag.Kind != helperclient.FlagDstarRadioMmdvmhost {
		t.Errorf("flag kind = %q, want %q", h.last.Flag.Kind, helperclient.FlagDstarRadioMmdvmhost)
	}
	if h.last.Value != false {
		t.Errorf("Enable should clear flag (value=false); got %v", h.last.Value)
	}
	if err := m.Disable(context.Background()); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if h.last.Value != true {
		t.Errorf("Disable should set flag (value=true); got %v", h.last.Value)
	}
}

func TestManager_LinkUnlink_ReturnDeferred(t *testing.T) {
	m := NewManager(nil)
	if err := m.Link(context.Background(), "W1AW B", "REF001 C"); !errors.Is(err, ErrDeferred) {
		t.Errorf("Link err = %v, want ErrDeferred", err)
	}
	if err := m.Unlink(context.Background(), "W1AW B"); !errors.Is(err, ErrDeferred) {
		t.Errorf("Unlink err = %v, want ErrDeferred", err)
	}
}

// TestLink_ReturnsDeferred is the specifically-requested test asserting that
// POST /api/v1/modes/dstar/link returns 501 with the structured deferred
// error body until Phase 5.1 lands the helper wiring.
func TestLink_ReturnsDeferred(t *testing.T) {
	h := &handler{manager: NewManager(nil)}
	req := httptest.NewRequest("POST", "/api/v1/modes/dstar/link", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	h.linkOrUnlink(rec, req)

	if rec.Code != http.StatusNotImplemented {
		t.Errorf("status = %d, want 501", rec.Code)
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v\nbody=%q", err, rec.Body.String())
	}
	if body.Error.Code != "deferred" {
		t.Errorf("error.code = %q, want 'deferred'", body.Error.Code)
	}
	if !strings.Contains(body.Error.Message, "deferred") {
		t.Errorf("error.message = %q; expected 'deferred' in text", body.Error.Message)
	}
}

func TestUnlink_ReturnsDeferred(t *testing.T) {
	h := &handler{manager: NewManager(nil)}
	req := httptest.NewRequest("POST", "/api/v1/modes/dstar/unlink", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	h.linkOrUnlink(rec, req)
	if rec.Code != http.StatusNotImplemented {
		t.Errorf("status = %d, want 501", rec.Code)
	}
}

func TestParseLinkLine_Outgoing(t *testing.T) {
	line := "2026-04-19 12:34:56  Some DExtra  Type: Repeater  Rptr: W1AW   B  Refl: XRF001 C  Dir: Outgoing"
	s, isLink, ok := ParseLinkLine(line, time.Now())
	if !ok {
		t.Fatal("expected match")
	}
	if !isLink {
		t.Fatal("expected isLink=true")
	}
	if s.Rptr == "" || s.Refl == "" {
		t.Errorf("empty fields in %+v", s)
	}
	if s.Dir != "Outgoing" {
		t.Errorf("Dir = %q", s.Dir)
	}
	if s.AtUnix == 0 {
		t.Error("AtUnix not parsed")
	}
}

func TestParseLinkLine_NonMatch(t *testing.T) {
	_, _, ok := ParseLinkLine("garbage line", time.Now())
	if ok {
		t.Fatal("expected no match")
	}
}

func TestManager_UpdateLink_ChangeDetection(t *testing.T) {
	m := NewManager(nil)
	a := LinkState{Rptr: "W1AW B", Refl: "REF001 C", AtUnix: 1}
	if _, changed := m.UpdateLink(a); !changed {
		t.Error("first insert should be a change")
	}
	if _, changed := m.UpdateLink(a); changed {
		t.Error("repeat insert should not be a change")
	}
	b := LinkState{Rptr: "W1AW B", Refl: "DCS002 C", AtUnix: 2}
	if _, changed := m.UpdateLink(b); !changed {
		t.Error("refl change should be a change")
	}
	if snap := m.Snapshot(); len(snap) != 1 {
		t.Errorf("Snapshot len = %d, want 1", len(snap))
	}
	if _, had := m.ClearLink("W1AW B"); !had {
		t.Error("ClearLink should report prior presence")
	}
	if _, had := m.ClearLink("W1AW B"); had {
		t.Error("ClearLink should not report presence after delete")
	}
}
