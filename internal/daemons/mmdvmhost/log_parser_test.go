package mmdvmhost

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.ParseInLocation("2006-01-02 15:04:05.000", s, time.UTC)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return tm
}

// feed drives a Parser with one LineEvent per input line, assuming every line
// carries its own MMDVM prefix. It returns every CallEvent the parser emits
// in order.
func feed(t *testing.T, p *Parser, lines []string) []CallEvent {
	t.Helper()
	var got []CallEvent
	for _, l := range lines {
		ev, ok := p.Process(LineEvent{Line: l})
		if ok {
			got = append(got, ev)
		}
	}
	return got
}

func feedFile(t *testing.T, p *Parser, path string) []CallEvent {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()

	var got []CallEvent
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	for s.Scan() {
		line := s.Text()
		if line == "" {
			continue
		}
		ev, ok := p.Process(LineEvent{Line: line})
		if ok {
			got = append(got, ev)
		}
	}
	if err := s.Err(); err != nil {
		t.Fatalf("scan: %v", err)
	}
	return got
}

func TestProcess_DMR_BothSlotsParseSeparately(t *testing.T) {
	p := NewParser(nil)
	lines := []string{
		"M: 2024-05-14 12:23:15.000 DMR Slot 1, received network voice header from 3100200 to TG 3100",
		"M: 2024-05-14 12:23:15.200 DMR Slot 2, received RF voice header from W2XYZ to TG 9",
		"M: 2024-05-14 12:23:18.400 DMR Slot 2, received RF end of voice transmission, 3.2 seconds, BER: 0.8%, RSSI: -71/-67/-74 dBm",
		"M: 2024-05-14 12:23:19.800 DMR Slot 1, received network end of voice transmission from 3100200 to TG 3100, 4.8 seconds, 0% packet loss, BER: 0.0%",
	}
	evs := feed(t, p, lines)
	if len(evs) != 4 {
		t.Fatalf("want 4 events, got %d", len(evs))
	}
	if evs[0].Kind != CallStarted || evs[0].Mode != ModeDMR || *evs[0].Slot != 1 ||
		evs[0].SrcCallsign != "3100200" || evs[0].Source != SourceNet {
		t.Errorf("event[0] mismatch: %+v", evs[0])
	}
	if evs[1].Kind != CallStarted || *evs[1].Slot != 2 || evs[1].SrcCallsign != "W2XYZ" ||
		evs[1].Source != SourceRF {
		t.Errorf("event[1] mismatch: %+v", evs[1])
	}
	if evs[2].Kind != CallEnded || *evs[2].Slot != 2 || evs[2].SrcCallsign != "W2XYZ" {
		t.Errorf("event[2] mismatch: %+v", evs[2])
	}
	if evs[2].CallUUID != evs[1].CallUUID {
		t.Errorf("slot 2 start/end UUID mismatch: %s vs %s", evs[1].CallUUID, evs[2].CallUUID)
	}
	if evs[3].Kind != CallEnded || *evs[3].Slot != 1 || evs[3].SrcCallsign != "3100200" {
		t.Errorf("event[3] mismatch: %+v", evs[3])
	}
	if evs[3].CallUUID != evs[0].CallUUID {
		t.Errorf("slot 1 start/end UUID mismatch: %s vs %s", evs[0].CallUUID, evs[3].CallUUID)
	}
	if evs[2].BER_pct == nil || *evs[2].BER_pct != 0.8 {
		t.Errorf("slot 2 BER not parsed: %+v", evs[2].BER_pct)
	}
	if evs[2].RSSI_dBm == nil || *evs[2].RSSI_dBm != -67 {
		t.Errorf("slot 2 RSSI not parsed: %+v", evs[2].RSSI_dBm)
	}
	if evs[3].Loss_pct == nil || *evs[3].Loss_pct != 0.0 {
		t.Errorf("slot 1 loss not parsed: %+v", evs[3].Loss_pct)
	}
}

func TestProcess_YSF_StartAndEnd(t *testing.T) {
	p := NewParser(nil)
	lines := []string{
		"M: 2024-05-14 12:05:20.000 YSF, received RF data from MW0MWZ     to ALL",
		"M: 2024-05-14 12:05:25.100 YSF, received RF end of transmission, 5.1 seconds, BER: 3.8%, RSSI: -78/-72/-80 dBm",
	}
	evs := feed(t, p, lines)
	if len(evs) != 2 {
		t.Fatalf("want 2 events, got %d", len(evs))
	}
	if evs[0].Mode != ModeYSF || evs[0].Source != SourceRF || evs[0].SrcCallsign != "MW0MWZ" {
		t.Errorf("YSF start: %+v", evs[0])
	}
	if evs[1].Kind != CallEnded || evs[1].BER_pct == nil || *evs[1].BER_pct != 3.8 {
		t.Errorf("YSF end: %+v", evs[1])
	}
	if evs[1].RSSI_dBm == nil || *evs[1].RSSI_dBm != -72 {
		t.Errorf("YSF RSSI: %+v", evs[1].RSSI_dBm)
	}
}

func TestProcess_DStar(t *testing.T) {
	p := NewParser(nil)
	lines := []string{
		"M: 2024-05-14 12:11:30.000 D-Star, received network header from M1XYZ  /NET  to CQCQCQ   via REF001 C",
		"M: 2024-05-14 12:11:34.000 D-Star, received network end of transmission, 4.0 seconds, 0% packet loss, BER: 0.0%",
	}
	evs := feed(t, p, lines)
	if len(evs) != 2 {
		t.Fatalf("want 2, got %d", len(evs))
	}
	if evs[0].Mode != ModeDStar || evs[0].SrcCallsign != "M1XYZ" || evs[0].Alias != "NET" {
		t.Errorf("D-Star start: %+v", evs[0])
	}
	if evs[0].DstTarget != "CQCQCQ" {
		t.Errorf("D-Star dst: %q", evs[0].DstTarget)
	}
	if evs[1].Kind != CallEnded || evs[1].CallUUID != evs[0].CallUUID {
		t.Errorf("D-Star end UUID mismatch: %+v", evs[1])
	}
}

func TestProcess_POCSAG_EmitsEndedOnly(t *testing.T) {
	p := NewParser(nil)
	lines := []string{
		"M: 2024-05-14 12:22:00.000 POCSAG, transmitted 1 frame(s) of data from 1 message(s)",
	}
	evs := feed(t, p, lines)
	if len(evs) != 1 {
		t.Fatalf("want 1 event, got %d", len(evs))
	}
	if evs[0].Kind != CallEnded || evs[0].Mode != ModePOCSAG || evs[0].SrcCallsign != "DAPNET" {
		t.Errorf("POCSAG: %+v", evs[0])
	}
}

func TestProcess_SkipsDebugAndTalkerAlias(t *testing.T) {
	p := NewParser(nil)
	lines := []string{
		"M: 2024-05-14 12:00:00.000 Debug: P25RX: pos/neg/centre/threshold 106 -105 0 106",
		"M: 2024-05-14 12:00:01.000 DMR Talker Alias (Data Format 1, Received 24/24 char): 'Hi'",
		"M: 2024-05-14 12:00:02.000 DMR Slot 2, Embedded Talker Alias Block 3",
		"M: 2024-05-14 12:00:03.000 DMR Slot 2, received RF CSBK Preamble CSBK (1 to follow) from M1ABC to TG 91",
	}
	evs := feed(t, p, lines)
	if len(evs) != 0 {
		t.Fatalf("want 0 events, got %d: %+v", len(evs), evs)
	}
}

func TestProcess_UTCRollover_DoesNotSplitCall(t *testing.T) {
	p := NewParser(nil)
	evs := feedFile(t, p, filepath.Join("..", "..", "..", "test", "fixtures", "mmdvm-logs", "utc-rollover.log"))
	if len(evs) != 2 {
		t.Fatalf("want 2 events (start, end), got %d", len(evs))
	}
	if evs[0].Kind != CallStarted || evs[1].Kind != CallEnded {
		t.Fatalf("bad kinds: %v / %v", evs[0].Kind, evs[1].Kind)
	}
	if evs[0].CallUUID != evs[1].CallUUID {
		t.Errorf("UUIDs differ across midnight: %s vs %s", evs[0].CallUUID, evs[1].CallUUID)
	}
	want := mustTime(t, "2024-05-14 23:59:58.000")
	if !evs[0].StartedAt.Equal(want) {
		t.Errorf("start time %s != %s", evs[0].StartedAt, want)
	}
	wantEnd := mustTime(t, "2024-05-15 00:00:01.500")
	if evs[1].EndedAt == nil || !evs[1].EndedAt.Equal(wantEnd) {
		t.Errorf("end time %v != %s", evs[1].EndedAt, wantEnd)
	}
}

func TestProcess_UnknownLineReturnsFalse(t *testing.T) {
	p := NewParser(nil)
	ev, ok := p.Process(LineEvent{Line: "M: 2024-05-14 12:00:00.000 Some future mode we don't know about"})
	if ok {
		t.Errorf("want ok=false, got event %+v", ev)
	}
	ev, ok = p.Process(LineEvent{Line: "not a prefixed line at all"})
	if ok {
		t.Errorf("want ok=false for non-prefix line, got %+v", ev)
	}
}

func TestProcess_TransmissionLost(t *testing.T) {
	p := NewParser(nil)
	lines := []string{
		"M: 2024-05-14 12:20:05.000 DMR Slot 2, received RF voice header from G0ABC to 5000",
		"M: 2024-05-14 12:20:06.100 DMR Slot 2, RF voice transmission lost, 1.1 seconds, BER: 6.5%",
	}
	evs := feed(t, p, lines)
	if len(evs) != 2 {
		t.Fatalf("want 2 events, got %d", len(evs))
	}
	if evs[1].Kind != CallEnded || evs[1].SrcCallsign != "G0ABC" {
		t.Errorf("lost end: %+v", evs[1])
	}
	if evs[1].BER_pct == nil || *evs[1].BER_pct != 6.5 {
		t.Errorf("lost BER: %+v", evs[1].BER_pct)
	}
}

// snapshot is the subset of CallEvent we serialise for golden-file comparison.
// Keeping it explicit (rather than marshalling CallEvent directly) protects
// the golden from accidental field drift: adding a field to CallEvent should
// require an intentional update here before the golden regenerates.
type snapshot struct {
	Kind        string   `json:"kind"`
	Mode        string   `json:"mode"`
	Slot        *int     `json:"slot,omitempty"`
	SrcCallsign string   `json:"src_callsign"`
	SrcID       *int64   `json:"src_id,omitempty"`
	DstTarget   string   `json:"dst_target,omitempty"`
	Source      string   `json:"source"`
	RSSIdBm     *int     `json:"rssi_dbm,omitempty"`
	BERPct      *float64 `json:"ber_pct,omitempty"`
	LossPct     *float64 `json:"loss_pct,omitempty"`
	StartedAt   string   `json:"started_at"`
	EndedAt     string   `json:"ended_at,omitempty"`
	DurationMs  *int64   `json:"duration_ms,omitempty"`
	Alias       string   `json:"alias,omitempty"`
	CallUUID    string   `json:"call_uuid"`
}

func snap(ev CallEvent) snapshot {
	s := snapshot{
		Kind:        ev.Kind.String(),
		Mode:        ev.Mode,
		Slot:        ev.Slot,
		SrcCallsign: ev.SrcCallsign,
		SrcID:       ev.SrcID,
		DstTarget:   ev.DstTarget,
		Source:      ev.Source,
		RSSIdBm:     ev.RSSI_dBm,
		BERPct:      ev.BER_pct,
		LossPct:     ev.Loss_pct,
		StartedAt:   ev.StartedAt.UTC().Format(time.RFC3339Nano),
		DurationMs:  ev.DurationMs,
		Alias:       ev.Alias,
		CallUUID:    ev.CallUUID,
	}
	if ev.EndedAt != nil {
		s.EndedAt = ev.EndedAt.UTC().Format(time.RFC3339Nano)
	}
	return s
}

func TestNormalDayGolden(t *testing.T) {
	fixture := filepath.Join("..", "..", "..", "test", "fixtures", "mmdvm-logs", "normal-day.log")
	golden := filepath.Join("..", "..", "..", "test", "fixtures", "mmdvm-logs", "golden", "normal-day.json")

	p := NewParser(nil)
	evs := feedFile(t, p, fixture)

	snapshots := make([]snapshot, 0, len(evs))
	for _, ev := range evs {
		snapshots = append(snapshots, snap(ev))
	}
	got, err := json.MarshalIndent(snapshots, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got = append(got, '\n')

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		t.Logf("updated golden: %s", golden)
		return
	}

	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden %s: %v (rerun with UPDATE_GOLDEN=1 to create)", golden, err)
	}
	if string(got) != string(want) {
		// Print a diff-friendly shape: the first line that differs.
		gotLines := strings.Split(string(got), "\n")
		wantLines := strings.Split(string(want), "\n")
		limit := len(gotLines)
		if len(wantLines) < limit {
			limit = len(wantLines)
		}
		for i := 0; i < limit; i++ {
			if gotLines[i] != wantLines[i] {
				t.Fatalf("golden mismatch at line %d\n  want: %s\n  got : %s", i+1, wantLines[i], gotLines[i])
			}
		}
		t.Fatalf("golden length mismatch: want %d lines, got %d", len(wantLines), len(gotLines))
	}
}
