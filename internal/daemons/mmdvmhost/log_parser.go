// Package mmdvmhost parses MMDVMHost daily-rotated text logs into structured
// call events. The reference for every regex in this file is
// Plans/research-notes/live-data-sources.md, which transcribes the line shapes
// from legacy MMDVMHost runs and the WPSD PHP getHeardList() state machine.
//
// Parser is a stateful single-threaded consumer: the caller (Agent A's
// fsnotify-backed watcher) hands it LineEvents in file order, and it emits at
// most one CallEvent per call. An in-flight map keyed by (mode, slot, src)
// correlates the initial voice-header line with its matching terminator.
package mmdvmhost

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CallEventKind distinguishes the two signals the parser emits. Mid-call
// lines return (_, false) so the caller drops them.
type CallEventKind int

const (
	CallStarted CallEventKind = iota + 1
	CallEnded
)

func (k CallEventKind) String() string {
	switch k {
	case CallStarted:
		return "started"
	case CallEnded:
		return "ended"
	default:
		return "unknown"
	}
}

// CallEvent is the shape Agents C (DB) and D (SSE) consume. Pointer fields
// are nil when the underlying value is absent in the log line (e.g. RSSI is
// RF-only, Slot is DMR-only). See Plans/data-model.md for the `calls` table.
type CallEvent struct {
	Kind        CallEventKind
	Mode        string
	Slot        *int
	SrcCallsign string
	SrcID       *int64
	DstTarget   string
	Source      string
	RSSI_dBm    *int
	BER_pct     *float64
	Loss_pct    *float64
	StartedAt   time.Time
	EndedAt     *time.Time
	DurationMs  *int64
	Alias       string
	CallUUID    string
}

// Canonical mode tags. Kept as exported constants so Agent C can import them
// for CHECK constraints / enum validation without copy-pasting string
// literals.
const (
	ModeDMR    = "DMR"
	ModeYSF    = "YSF"
	ModeP25    = "P25"
	ModeNXDN   = "NXDN"
	ModeDStar  = "DSTAR"
	ModeM17    = "M17"
	ModePOCSAG = "POCSAG"
)

// Source tags.
const (
	SourceRF  = "rf"
	SourceNet = "net"
)

// Line-prefix parser. MMDVMHost writes two prefixes: `M:` for "message" and
// `D:` for "debug". getHeardList() filters to `^M.*` but ignoring the D lines
// drops nothing we care about for call accounting. We accept both so a future
// loglevel change doesn't silently break us.
//
// Example: `M: 2024-01-15 14:23:45.123 DMR Slot 2, received network voice header from M1ABC to TG 1`
var prefixRE = regexp.MustCompile(`^([MD]): (\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}) (.*)$`)

// Voice-header lines (one call starts). The capture groups are named so the
// switch in parseStart stays readable.
//
// DMR:    `DMR Slot <n>, received (network|RF) voice header from <src> to <dst>`
// DMR alt: `DMR Slot <n>, received (network|RF) voice header from <src> to TG <dst>`
// YSF:    `YSF, received (network|RF) data from <src> to <dst> [at <repeater>]`
// D-Star: `D-Star, received (network|RF) header from <src>/<suffix> to <dst> via <reflector>`
// P25:    `P25, received (network|RF) transmission from <src> to TG <dst>`
// NXDN:   `NXDN, received (network|RF) transmission from <src> to TG <dst>`
// M17:    `M17, received (network|RF) voice transmission from <src> to <dst>`
var (
	dmrStartRE = regexp.MustCompile(
		`^DMR Slot (?P<slot>[12]), received (?P<src_kind>network|RF) voice header from (?P<src>\S+) to (?P<dst>.+?)\s*$`,
	)
	ysfStartRE = regexp.MustCompile(
		`^YSF, received (?P<src_kind>network|RF) data from (?P<src>\S+)\s+to (?P<dst>[^\s].*?)(?:\s+at\s+(?P<rep>\S+))?\s*$`,
	)
	// D-Star's "from" field is fixed-width-padded callsign + optional `/suffix`
	// (e.g. `M1ABC   /HEAD`). The target column is similarly padded, and the
	// optional `via <reflector>` trails. We allow arbitrary whitespace inside
	// the "from" slot and strip padding in handleDStar.
	dstarStartRE = regexp.MustCompile(
		`^D-Star, received (?P<src_kind>network|RF) header from (?P<src>\S+)(?:\s*/\s*(?P<suffix>\S+))?\s+to\s+(?P<dst>\S+)(?:\s+via(?:\s+(?P<via>\S.*))?)?\s*$`,
	)
	p25StartRE = regexp.MustCompile(
		`^P25, received (?P<src_kind>network|RF) transmission from (?P<src>\S+) to (?P<dst>.+?)\s*$`,
	)
	nxdnStartRE = regexp.MustCompile(
		`^NXDN, received (?P<src_kind>network|RF) transmission from (?P<src>\S+) to (?P<dst>.+?)\s*$`,
	)
	m17StartRE = regexp.MustCompile(
		`^M17, received (?P<src_kind>network|RF) voice transmission from (?P<src>\S+) to (?P<dst>.+?)\s*$`,
	)
)

// Terminator lines (one call ends).
//
// DMR RF:   `DMR Slot <n>, received RF end of voice transmission, 1.8 seconds, BER: 3.9%`
// DMR RF:   `DMR Slot <n>, received RF end of voice transmission from <src> to TG <dst>, 1.8 seconds, BER: 3.9%`
// DMR NET:  `DMR Slot <n>, received network end of voice transmission from <src> to TG <dst>, 0.0 seconds, 0% packet loss, BER: 0.0%`
// DMR lost: `DMR Slot <n>, RF voice transmission lost, 1.1 seconds, BER: 6.5%`
// DMR wdog: `DMR Slot <n>, network watchdog has expired, <n> seconds, ...`
// YSF:      `YSF, received RF end of transmission, 5.1 seconds, BER: 3.8%`
// YSF wdog: `YSF, network watchdog has expired, 5.0 seconds, 0% packet loss, BER: 0.0%`
// D-Star:   `D-Star, received RF end of transmission, 1.0 seconds, BER: 0.0%`
// D-Star nt:`D-Star, received network end of transmission, 0.0 seconds, 0% packet loss, BER: 0.0%`
// P25 RF:   `P25, received RF end of transmission, 0.4 seconds, BER: 0.0%`
// P25 NET:  `P25, network end of transmission, 1.8 seconds, 0% packet loss`
// NXDN:     mirrors P25 shape.
// POCSAG:   `POCSAG, transmitted 1 frame(s) of data from 1 message(s)` — no src.
var (
	dmrEndRE = regexp.MustCompile(
		`^DMR Slot (?P<slot>[12]), ` +
			`(?:received (?P<src_kind>network|RF) end of voice transmission` +
			`(?:\s+from\s+(?P<src>\S+)\s+to\s+(?P<dst>.+?))?` +
			`|(?P<lost_kind>RF|network) voice transmission lost` +
			`|(?P<wdog>network) watchdog has expired` +
			`|user has timed out` +
			`), (?P<body>.+)$`,
	)
	ysfEndRE = regexp.MustCompile(
		`^YSF, ` +
			`(?:received (?P<src_kind>network|RF) end of transmission` +
			`|(?P<wdog>network) watchdog has expired` +
			`|user has timed out` +
			`), (?P<body>.+)$`,
	)
	dstarEndRE = regexp.MustCompile(
		`^D-Star, ` +
			`(?:received (?P<src_kind>network|RF) end of transmission` +
			`|(?P<wdog>network) watchdog has expired` +
			`|user has timed out` +
			`), (?P<body>.+)$`,
	)
	p25EndRE = regexp.MustCompile(
		`^P25, ` +
			`(?:received (?P<src_kind1>network|RF) end of transmission` +
			`|(?P<src_kind2>network) end of transmission` +
			`|(?P<wdog>network) watchdog has expired` +
			`|user has timed out` +
			`), (?P<body>.+)$`,
	)
	nxdnEndRE = regexp.MustCompile(
		`^NXDN, ` +
			`(?:received (?P<src_kind1>network|RF) end of transmission` +
			`|(?P<src_kind2>network) end of transmission` +
			`|(?P<wdog>network) watchdog has expired` +
			`|user has timed out` +
			`), (?P<body>.+)$`,
	)
	m17EndRE = regexp.MustCompile(
		`^M17, received (?P<src_kind>network|RF) end of transmission, (?P<body>.+)$`,
	)
	pocsagRE = regexp.MustCompile(
		`^POCSAG, transmitted (?P<frames>\d+) frame\(s\) of data from (?P<messages>\d+) message\(s\)$`,
	)
)

// Body fragments. The `body` capture in each end regex is a comma-list like
// `1.8 seconds, BER: 3.9%` (RF), `0.0 seconds, 0% packet loss, BER: 0.0%` (net),
// or `1.1 seconds, BER: 6.5%, RSSI: -70/-65/-75 dBm` (some firmwares). We walk
// it with helpers rather than a monolithic regex so a new field doesn't
// regress the others.
var (
	durationRE = regexp.MustCompile(`(?P<sec>[0-9]+\.[0-9]+)\s+seconds`)
	lossRE     = regexp.MustCompile(`(?P<pct>[0-9]+(?:\.[0-9]+)?)\s*%\s*packet\s+loss`)
	berRE      = regexp.MustCompile(`BER:\s*(?P<pct>[0-9]+(?:\.[0-9]+)?)\s*%`)
	// RSSI line: `RSSI: -70/-65/-75 dBm` (peak/avg/min). We take the average
	// field so the DB sees a single int — matches the WPSD PHP which also
	// reads the trailing `/NN` value.
	rssiRE = regexp.MustCompile(`RSSI:\s*-?[0-9]+/(?P<avg>-?[0-9]+)/-?[0-9]+\s*dBm`)
)

// inflight tracks a call between its header and its terminator. We key by
// (mode, slot, src) because a single hotspot can run simultaneous DMR slot-1
// and slot-2 calls. Callsign is part of the key so two back-to-back callers
// on the same slot don't silently merge.
type inflightKey struct {
	mode string
	slot int
	src  string
}

type inflightState struct {
	ev       CallEvent
	lastSeen time.Time
}

// Parser is the single-goroutine driver. Not safe for concurrent use.
type Parser struct {
	log      *slog.Logger
	inflight map[inflightKey]*inflightState
}

// NewParser constructs a parser with an initialised in-flight map. A nil
// logger is replaced with slog.Default() so callers can pass nil in tests.
func NewParser(log *slog.Logger) *Parser {
	if log == nil {
		log = slog.Default()
	}
	return &Parser{
		log:      log,
		inflight: make(map[inflightKey]*inflightState),
	}
}

// Process consumes one LineEvent and returns (event, true) when a CallStarted
// or CallEnded is ready; (_, false) for mid-call, malformed, or uninteresting
// lines. It never panics; unknown shapes are Debug-logged and dropped.
func (p *Parser) Process(ev LineEvent) (CallEvent, bool) {
	ts, body, ok := p.stripPrefix(ev)
	if !ok {
		return CallEvent{}, false
	}

	// Fast-path skips that getHeardList() also drops. Keeping these as a flat
	// list rather than a single regex matches the PHP semantics one-for-one.
	if shouldSkip(body) {
		return CallEvent{}, false
	}

	if strings.HasPrefix(body, "DMR Slot ") {
		if c, ok := p.handleDMR(ts, body); ok {
			return c, true
		}
		return CallEvent{}, false
	}
	if strings.HasPrefix(body, "YSF,") {
		if c, ok := p.handleSimpleMode(ts, body, ModeYSF, ysfStartRE, ysfEndRE); ok {
			return c, true
		}
		return CallEvent{}, false
	}
	if strings.HasPrefix(body, "D-Star,") {
		if c, ok := p.handleDStar(ts, body); ok {
			return c, true
		}
		return CallEvent{}, false
	}
	if strings.HasPrefix(body, "P25,") {
		if c, ok := p.handleSimpleMode(ts, body, ModeP25, p25StartRE, p25EndRE); ok {
			return c, true
		}
		return CallEvent{}, false
	}
	if strings.HasPrefix(body, "NXDN,") {
		if c, ok := p.handleSimpleMode(ts, body, ModeNXDN, nxdnStartRE, nxdnEndRE); ok {
			return c, true
		}
		return CallEvent{}, false
	}
	if strings.HasPrefix(body, "M17,") {
		if c, ok := p.handleSimpleMode(ts, body, ModeM17, m17StartRE, m17EndRE); ok {
			return c, true
		}
		return CallEvent{}, false
	}
	if strings.HasPrefix(body, "POCSAG,") {
		if c, ok := p.handlePOCSAG(ts, body); ok {
			return c, true
		}
		return CallEvent{}, false
	}

	p.log.Debug("mmdvm parser: unrecognised line", "body", body)
	return CallEvent{}, false
}

// stripPrefix normalises the line to (timestamp, rest). It trusts LineEvent.TS
// when non-zero so Agent A can hand off an already-parsed value; otherwise it
// parses the `M: YYYY-MM-DD HH:MM:SS.mmm` prefix itself, in UTC to match the
// getMMDVMLog() gmdate() filename convention.
func (p *Parser) stripPrefix(ev LineEvent) (time.Time, string, bool) {
	m := prefixRE.FindStringSubmatch(ev.Line)
	if m == nil {
		return time.Time{}, "", false
	}
	body := m[3]
	if !ev.TS.IsZero() {
		return ev.TS, body, true
	}
	ts, err := time.ParseInLocation("2006-01-02 15:04:05.000", m[2], time.UTC)
	if err != nil {
		p.log.Debug("mmdvm parser: bad timestamp", "raw", m[2], "err", err)
		return time.Time{}, "", false
	}
	return ts, body, true
}

// shouldSkip mirrors the noise filter in getHeardList(). Ordered by how often
// each substring shows up in a representative log so the common case returns
// fast.
func shouldSkip(body string) bool {
	needles := [...]string{
		"Debug:",
		"CSBK Preamble",
		"Preamble CSBK",
		"Embedded Talker Alias",
		"DMR Talker Alias",
		", Talker Alias ",
		", text Data: ",
		", data text",
		"BS_Dwn_Act",
		"invalid access",
		"packet received from an invalid source",
		"received RF header for wrong repeater",
		"unable to decode the network CSBK",
		"overflow in the DMR slot RF queue",
		"overflow in the System Fusion RF queue",
		"non repeater RF header received",
		"Valid ",
		"Invalid ",
		"CSBK",
	}
	for _, n := range needles {
		if strings.Contains(body, n) {
			return true
		}
	}
	return false
}

func (p *Parser) handleDMR(ts time.Time, body string) (CallEvent, bool) {
	if m := dmrStartRE.FindStringSubmatch(body); m != nil {
		slot, _ := strconv.Atoi(named(m, dmrStartRE, "slot"))
		src := named(m, dmrStartRE, "src")
		dst := trimTarget(named(m, dmrStartRE, "dst"))
		srcKind := named(m, dmrStartRE, "src_kind")
		return p.emitStart(ts, ModeDMR, &slot, src, dst, srcKind), true
	}
	if m := dmrEndRE.FindStringSubmatch(body); m != nil {
		slot, _ := strconv.Atoi(named(m, dmrEndRE, "slot"))
		srcKind := firstNonEmpty(
			named(m, dmrEndRE, "src_kind"),
			named(m, dmrEndRE, "lost_kind"),
			named(m, dmrEndRE, "wdog"),
		)
		endBody := named(m, dmrEndRE, "body")
		srcOnLine := named(m, dmrEndRE, "src")
		return p.emitEnd(ts, ModeDMR, &slot, srcOnLine, srcKind, endBody)
	}
	return CallEvent{}, false
}

func (p *Parser) handleSimpleMode(
	ts time.Time, body, mode string, startRE, endRE *regexp.Regexp,
) (CallEvent, bool) {
	if m := startRE.FindStringSubmatch(body); m != nil {
		src := strings.TrimSpace(named(m, startRE, "src"))
		dst := trimTarget(named(m, startRE, "dst"))
		srcKind := named(m, startRE, "src_kind")
		return p.emitStart(ts, mode, nil, src, dst, srcKind), true
	}
	if m := endRE.FindStringSubmatch(body); m != nil {
		srcKind := firstNonEmpty(
			named(m, endRE, "src_kind"),
			named(m, endRE, "src_kind1"),
			named(m, endRE, "src_kind2"),
			named(m, endRE, "wdog"),
		)
		endBody := named(m, endRE, "body")
		return p.emitEnd(ts, mode, nil, "", srcKind, endBody)
	}
	return CallEvent{}, false
}

func (p *Parser) handleDStar(ts time.Time, body string) (CallEvent, bool) {
	if m := dstarStartRE.FindStringSubmatch(body); m != nil {
		src := named(m, dstarStartRE, "src")
		dst := strings.TrimSpace(named(m, dstarStartRE, "dst"))
		srcKind := named(m, dstarStartRE, "src_kind")
		ev := p.emitStart(ts, ModeDStar, nil, src, dst, srcKind)
		// D-Star suffix lives in getHeardList as the ID field. Keep it here too.
		if suffix := named(m, dstarStartRE, "suffix"); suffix != "" {
			ev.Alias = suffix
		}
		return ev, true
	}
	if m := dstarEndRE.FindStringSubmatch(body); m != nil {
		srcKind := firstNonEmpty(
			named(m, dstarEndRE, "src_kind"),
			named(m, dstarEndRE, "wdog"),
		)
		endBody := named(m, dstarEndRE, "body")
		return p.emitEnd(ts, ModeDStar, nil, "", srcKind, endBody)
	}
	return CallEvent{}, false
}

// handlePOCSAG emits a single CallEnded for each POCSAG "transmitted" line.
// POCSAG has no per-call start marker in the MMDVM log — the daemon only logs
// the already-transmitted frame count — so we synthesise a zero-length call
// with the same start/end timestamp and a synthetic "DAPNET" callsign that
// matches what getHeardList() renders.
func (p *Parser) handlePOCSAG(ts time.Time, body string) (CallEvent, bool) {
	if pocsagRE.FindStringSubmatch(body) == nil {
		return CallEvent{}, false
	}
	ended := ts
	ev := CallEvent{
		Kind:        CallEnded,
		Mode:        ModePOCSAG,
		SrcCallsign: "DAPNET",
		Source:      SourceNet,
		StartedAt:   ts,
		EndedAt:     &ended,
		DurationMs:  int64Ptr(0),
	}
	ev.CallUUID = callUUID(ts, ModePOCSAG, nil, "DAPNET")
	return ev, true
}

func (p *Parser) emitStart(
	ts time.Time, mode string, slot *int, src, dst, srcKind string,
) CallEvent {
	source := SourceRF
	if strings.EqualFold(srcKind, "network") {
		source = SourceNet
	}
	ev := CallEvent{
		Kind:        CallStarted,
		Mode:        mode,
		Slot:        slot,
		SrcCallsign: strings.TrimSpace(src),
		DstTarget:   strings.TrimSpace(dst),
		Source:      source,
		StartedAt:   ts,
	}
	if id, ok := parseSrcID(mode, src); ok {
		ev.SrcID = &id
	}
	ev.CallUUID = callUUID(ts, mode, slot, ev.SrcCallsign)

	key := inflightKey{mode: mode, slot: slotInt(slot), src: ev.SrcCallsign}
	p.inflight[key] = &inflightState{ev: ev, lastSeen: ts}
	return ev
}

// emitEnd looks up the in-flight entry for this mode/slot. If none exists
// (e.g. the parser started mid-stream), it still emits a CallEnded with a
// fresh UUID so downstream sees the event — Agent C's DB layer can choose
// to upsert on UUID and ignore orphan ends if it wants.
func (p *Parser) emitEnd(
	ts time.Time, mode string, slot *int, srcOnLine, srcKind, endBody string,
) (CallEvent, bool) {
	source := SourceRF
	if strings.EqualFold(srcKind, "network") {
		source = SourceNet
	}

	// Find the matching start. Some firmwares repeat src on the end line;
	// prefer that hint when present, otherwise fall back to any in-flight
	// entry for (mode, slot).
	var state *inflightState
	key := inflightKey{mode: mode, slot: slotInt(slot), src: strings.TrimSpace(srcOnLine)}
	if s, ok := p.inflight[key]; ok && srcOnLine != "" {
		state = s
	} else {
		for k, s := range p.inflight {
			if k.mode == mode && k.slot == slotInt(slot) {
				state = s
				key = k
				break
			}
		}
	}

	endedAt := ts
	ev := CallEvent{
		Kind:      CallEnded,
		Mode:      mode,
		Slot:      slot,
		Source:    source,
		StartedAt: ts,
		EndedAt:   &endedAt,
	}
	if state != nil {
		ev.SrcCallsign = state.ev.SrcCallsign
		ev.SrcID = state.ev.SrcID
		ev.DstTarget = state.ev.DstTarget
		ev.StartedAt = state.ev.StartedAt
		ev.CallUUID = state.ev.CallUUID
		ev.Alias = state.ev.Alias
		// Trust the start-line source over the end-line inference: an RF
		// start can report a network watchdog without really changing flavour.
		if state.ev.Source != "" {
			ev.Source = state.ev.Source
		}
		delete(p.inflight, key)
	} else {
		ev.SrcCallsign = strings.TrimSpace(srcOnLine)
		ev.CallUUID = callUUID(ts, mode, slot, ev.SrcCallsign)
	}

	dur := ev.EndedAt.Sub(ev.StartedAt).Milliseconds()
	if dur < 0 {
		dur = 0
	}
	ev.DurationMs = &dur

	applyEndBody(&ev, endBody)
	return ev, true
}

// applyEndBody extracts BER/RSSI/loss from the comma-list tail of a terminator
// line. Missing fields stay nil — callers cannot tell "absent" from "zero"
// otherwise, and the WPSD UI actively distinguishes "---" (absent) from "0.0%"
// in the BER column.
func applyEndBody(ev *CallEvent, body string) {
	if m := durationRE.FindStringSubmatch(body); m != nil {
		if sec, err := strconv.ParseFloat(m[1], 64); err == nil {
			ms := int64(sec*1000 + 0.5)
			ev.DurationMs = &ms
			if ev.EndedAt != nil {
				derived := ev.StartedAt.Add(time.Duration(ms) * time.Millisecond)
				// If the log-derived duration disagrees with wall-clock, trust
				// the log — the PHP UI always renders log-duration verbatim.
				if derived.After(ev.StartedAt) {
					ev.EndedAt = &derived
				}
			}
		}
	}
	if m := lossRE.FindStringSubmatch(body); m != nil {
		if pct, err := strconv.ParseFloat(m[1], 64); err == nil {
			ev.Loss_pct = &pct
		}
	}
	if m := berRE.FindStringSubmatch(body); m != nil {
		if pct, err := strconv.ParseFloat(m[1], 64); err == nil {
			ev.BER_pct = &pct
		}
	}
	if m := rssiRE.FindStringSubmatch(body); m != nil {
		if v, err := strconv.Atoi(m[1]); err == nil {
			ev.RSSI_dBm = &v
		}
	}
}

// parseSrcID converts the DMR-style numeric callsign field to an int64 when
// that's what we're looking at. Only DMR ever uses a bare integer in the
// "from <src>" slot; other modes keep the string form.
func parseSrcID(mode, src string) (int64, bool) {
	if mode != ModeDMR {
		return 0, false
	}
	id, err := strconv.ParseInt(strings.TrimSpace(src), 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

// trimTarget strips trailing caller-name annotations (" - Name ...") and
// collapses runs of whitespace — YSF sometimes left-pads target to 10 chars.
func trimTarget(raw string) string {
	t := strings.TrimSpace(raw)
	if i := strings.Index(t, " - Name"); i >= 0 {
		t = strings.TrimSpace(t[:i])
	}
	for strings.Contains(t, "  ") {
		t = strings.ReplaceAll(t, "  ", " ")
	}
	return t
}

func named(m []string, re *regexp.Regexp, name string) string {
	i := re.SubexpIndex(name)
	if i < 0 || i >= len(m) {
		return ""
	}
	return m[i]
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func int64Ptr(v int64) *int64 { return &v }

func slotInt(s *int) int {
	if s == nil {
		return 0
	}
	return *s
}

// callUUID is a stable hex-sha256 prefix so start and end events carry the
// same ID. Using the start timestamp + mode + slot + src means two callers
// that start inside the same millisecond still differ by src. The 16-char
// prefix gives 64 bits of uniqueness — the `calls` table is bounded to 90
// days of retention so collision risk is negligible.
func callUUID(started time.Time, mode string, slot *int, src string) string {
	var slotStr string
	if slot != nil {
		slotStr = strconv.Itoa(*slot)
	}
	h := sha256.Sum256(fmt.Appendf(nil, "%d|%s|%s|%s",
		started.UTC().UnixNano(), mode, slotStr, src))
	return hex.EncodeToString(h[:8])
}
