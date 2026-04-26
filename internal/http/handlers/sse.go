package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/db/models"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// RecentCallsLimit is the row count served on the initial /events/calls
// snapshot. Matches Plans/api-contracts.md (GET /api/v1/calls default).
const RecentCallsLimit = 50

// callsRecentReader is the narrow interface the SSE handler needs from the
// calls repo. Split out as an interface so tests can swap in a fake without
// standing up SQLite.
type callsRecentReader interface {
	RecentCalls(ctx context.Context, limit int) ([]models.Call, error)
}

// EventsCalls handles GET /events/calls. It subscribes the client to the
// hub's "calls" channel, emits an initial calls.recent snapshot of the last
// N rows, then streams live call.started / call.ended frames until the peer
// disconnects.
func (h *Handlers) EventsCalls(w http.ResponseWriter, r *http.Request) {
	if h.SSE == nil {
		http.Error(w, "sse disabled", http.StatusServiceUnavailable)
		return
	}

	ch := h.SSE.Channel("calls")
	lastEventID := r.Header.Get("Last-Event-ID")

	initial := func(cl *sse.Client) error {
		if h.CallsReader == nil {
			return cl.Send("calls.recent", map[string]any{"calls": []any{}})
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		calls, err := h.CallsReader.RecentCalls(ctx, RecentCallsLimit)
		if err != nil {
			h.Log.Warn("events/calls snapshot failed", "err", err)
			return cl.Send("calls.recent", map[string]any{"calls": []any{}})
		}
		return cl.Send("calls.recent", map[string]any{"calls": renderCallsJSON(calls)})
	}

	if err := ch.Subscribe(r.Context(), w, lastEventID, initial); err != nil {
		h.Log.Debug("events/calls closed", "err", err)
	}
}

// callJSON is the wire shape the browser sees for each row inside the
// calls.recent snapshot and the call.started / call.ended frames the
// pipeline publishes. Keeping a dedicated struct (rather than marshalling
// models.Call directly) means we can evolve the DB row shape without
// breaking the SSE client schema.
type callJSON struct {
	ID          int64    `json:"id,omitempty"`
	UUID        string   `json:"uuid,omitempty"`
	Mode        string   `json:"mode"`
	Slot        *int64   `json:"slot,omitempty"`
	Src         string   `json:"src"`
	SrcID       *int64   `json:"src_id,omitempty"`
	Dst         string   `json:"dst,omitempty"`
	Source      string   `json:"source"`
	RSSIDbm     *int64   `json:"rssi_dbm,omitempty"`
	BERPct      *float64 `json:"ber_pct,omitempty"`
	LossPct     *float64 `json:"loss_pct,omitempty"`
	StartedAtMs int64    `json:"started_at"`
	EndedAtMs   *int64   `json:"ended_at,omitempty"`
	DurationMs  *int64   `json:"duration_ms,omitempty"`
	Alias       string   `json:"alias,omitempty"`
}

func renderCallsJSON(rows []models.Call) []callJSON {
	out := make([]callJSON, 0, len(rows))
	for _, c := range rows {
		row := callJSON{
			ID:          c.ID,
			Mode:        c.Mode,
			Slot:        c.Slot,
			Src:         c.SrcCallsign,
			SrcID:       c.SrcID,
			Source:      c.Source,
			RSSIDbm:     c.RSSIDbm,
			BERPct:      c.BERPct,
			LossPct:     c.LossPct,
			StartedAtMs: c.Started.UTC().UnixMilli(),
			DurationMs:  c.DurationMs,
		}
		if c.DstTarget != nil {
			row.Dst = *c.DstTarget
		}
		if c.Ended != nil {
			ms := c.Ended.UTC().UnixMilli()
			row.EndedAtMs = &ms
		}
		if c.Alias != nil {
			row.Alias = *c.Alias
		}
		out = append(out, row)
	}
	return out
}
