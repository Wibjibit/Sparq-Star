package pocsag

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	modes "github.com/Wibjibit/Sparq-Star/internal/modes"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// ChannelName is the SSE channel clients subscribe to for incoming
// DAPNET pages. Matches Plans/sse-channel-registry.md.
const ChannelName = "pocsag"

// LogFilenamePattern is the Go reference-time pattern for
// DAPNETGateway's daily-rotated log file. Combined with
// internal/daemons/common/rollover.go at tail startup.
const LogFilenamePattern = "DAPNETGateway-2006-01-02.log"

// Message is the decoded shape published on the SSE channel. Fields
// follow the legacy WPSD pocsag_table.php layout: time / slot / RIC /
// message text. Personal vs global split is Q-18 — not addressed here.
type Message struct {
	TimeUTC string `json:"time_utc"`
	Slot    string `json:"slot"`
	RIC     string `json:"ric"`
	Text    string `json:"text"`
}

// messagePattern captures lines emitted by DAPNETGateway that carry a
// page. Format per legacy pocsag_table.php / pocsag-live-data.php:
//
//	2026-04-19 12:34:56.789  M: ... Slot: 1 ... RIC: 1234567, "hello world"
//
// The parser below uses token indexing rather than this regex for the
// body; the regex merely validates that a line carries a payload
// (quoted message text) before we bother parsing it.
var messagePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+ .*"[^"]*"\s*$`)

// parseLine extracts a Message from one DAPNETGateway log line. Returns
// nil (no error) for lines that do not carry a page — tests assert on
// the nil path too. Indexing mirrors the legacy PHP: fields[0]=date,
// fields[1]=time, fields[6]=slot, fields[8]=ric (with trailing comma).
//
// TODO(Q-18): the legacy dashboard inserts a `<MY_RIC>` sentinel line
// into the log-line slice before rendering to split personal vs global.
// Sparq should grow a config-driven filter here once we design the
// admin UI for MY_RIC; see Plans/open-questions.md Q-18.
func parseLine(line string) *Message {
	line = strings.TrimRight(line, "\r\n")
	if !messagePattern.MatchString(line) {
		return nil
	}
	// Extract the quoted message body first so the surviving prefix is
	// whitespace-tokenisable.
	firstQuote := strings.Index(line, `"`)
	lastQuote := strings.LastIndex(line, `"`)
	if firstQuote < 0 || lastQuote <= firstQuote {
		return nil
	}
	text := line[firstQuote+1 : lastQuote]

	prefix := strings.TrimSpace(line[:firstQuote])
	fields := strings.Fields(prefix)
	if len(fields) < 9 {
		return nil
	}
	date := fields[0]
	// Legacy PHP trims the trailing " msec" unit on the time field —
	// keep the seconds.millis portion but drop any trailing punctuation.
	timestamp := strings.TrimRight(fields[1], ":,")
	slot := strings.TrimRight(fields[6], ",:")
	ric := strings.TrimRight(fields[8], ",:")

	return &Message{
		TimeUTC: date + "T" + timestamp + "Z",
		Slot:    slot,
		RIC:     ric,
		Text:    sanitizeText(text),
	}
}

// sanitizeText strips non-printable bytes the same way legacy WPSD does
// before echoing to HTML. The SSE consumer still HTML-escapes on render,
// but stripping control characters keeps SSE frames well-formed.
func sanitizeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= 0x20 && r < 0x7f {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// PublishMessage hands a parsed Message off to the SSE hub. Extracted so
// the log-tail goroutine and unit tests share one entry point.
func PublishMessage(hub *sse.Hub, m Message) int64 {
	if hub == nil {
		return 0
	}
	return hub.Channel(ChannelName).Publish("pocsag.message", m)
}

// eventsHandler serves GET /events/pocsag. It subscribes the client to
// the pocsag channel and blocks until the client disconnects.
func eventsHandler(deps modes.Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if deps.SSE == nil {
			http.Error(w, "sse not available", http.StatusServiceUnavailable)
			return
		}
		ch := deps.SSE.Channel(ChannelName)
		lastID := r.Header.Get("Last-Event-ID")
		hello := Message{TimeUTC: time.Now().UTC().Format(time.RFC3339)}
		err := ch.Subscribe(r.Context(), w, lastID, func(cl *sse.Client) error {
			return cl.Send("pocsag.hello", hello)
		})
		if err != nil && deps.Log != nil {
			deps.Log.Debug("pocsag: sse subscribe ended", "err", err)
		}
	}
}
