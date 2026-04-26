package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/Wibjibit/Sparq-Star/internal/daemons/mmdvmhost"
	"github.com/Wibjibit/Sparq-Star/internal/db/repo"
	"github.com/Wibjibit/Sparq-Star/internal/sse"
)

// maxInflightCalls caps the parser-start -> DB-id correlator map so a parser
// that stops emitting terminators (misparse, long-running reflector call)
// cannot leak memory indefinitely.
const maxInflightCalls = 1000

// callPipeline glues the watcher -> parser -> repo -> hub chain together.
// It owns no state visible to HTTP handlers: handlers read from the repo
// and receive live events through the SSE hub, never from this struct.
type callPipeline struct {
	log      *slog.Logger
	watcher  *mmdvmhost.Watcher
	parser   *mmdvmhost.Parser
	repo     *repo.Repo
	channel  *sse.Channel
	inflight *uuidLedger
}

func newCallPipeline(
	log *slog.Logger,
	watcher *mmdvmhost.Watcher,
	parser *mmdvmhost.Parser,
	calls *repo.Repo,
	channel *sse.Channel,
) *callPipeline {
	return &callPipeline{
		log:      log,
		watcher:  watcher,
		parser:   parser,
		repo:     calls,
		channel:  channel,
		inflight: newUUIDLedger(maxInflightCalls),
	}
}

// Run owns three goroutines: the watcher (external package), the parser/DB
// bridge that reads LineEvents and publishes SSE frames, and a supervisor
// that tears the lot down when ctx is cancelled. Returns the first non-nil
// error observed across any component.
func (p *callPipeline) Run(ctx context.Context) error {
	lines := make(chan mmdvmhost.LineEvent, 256)

	var (
		wg      sync.WaitGroup
		errOnce sync.Once
		firstE  error
	)
	recordErr := func(err error) {
		if err == nil || errors.Is(err, context.Canceled) {
			return
		}
		errOnce.Do(func() { firstE = err })
	}

	subCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := p.watcher.Run(subCtx, lines); err != nil {
			p.log.Error("mmdvm watcher exited", "err", err)
			recordErr(fmt.Errorf("watcher: %w", err))
			cancel()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		p.consume(subCtx, lines)
	}()

	<-subCtx.Done()
	// Close the line channel so the consumer drains and exits. Closing the
	// channel the watcher writes to is unsafe (the watcher may still be
	// running); instead we rely on ctx cancellation to bring the watcher
	// home first.
	wg.Wait()
	close(lines)
	return firstE
}

// consume is the single goroutine that reads LineEvents, runs them through
// the parser, and translates any resulting CallEvent into a repo call plus
// an SSE publish. Pointer-to-receiver makes the ledger lookups cheap.
func (p *callPipeline) consume(ctx context.Context, lines <-chan mmdvmhost.LineEvent) {
	for {
		select {
		case <-ctx.Done():
			return
		case line, ok := <-lines:
			if !ok {
				return
			}
			ev, emit := p.parser.Process(line)
			if !emit {
				continue
			}
			p.handle(ctx, ev)
		}
	}
}

// handle is the translation between mmdvmhost.CallEvent (fat union with a
// Kind discriminator) and the narrow repo API. The mapping from CallUUID to
// the DB's autoincrement id lives in the uuidLedger; a call.started inserts
// and stashes, a call.ended looks up, updates, and deletes.
func (p *callPipeline) handle(ctx context.Context, ev mmdvmhost.CallEvent) {
	switch ev.Kind {
	case mmdvmhost.CallStarted:
		id, err := p.repo.InsertStart(ctx, toRepoStart(ev))
		if err != nil {
			p.log.Warn("insert call start", "err", err, "uuid", ev.CallUUID)
			return
		}
		p.inflight.put(ev.CallUUID, id)
		if err := p.repo.UpsertHeard(ctx, ev.Mode, ev.SrcCallsign, id, ev.StartedAt); err != nil {
			p.log.Warn("upsert heard on start", "err", err, "callsign", ev.SrcCallsign)
		}
		p.channel.Publish("call.started", callStartedJSON(ev))

	case mmdvmhost.CallEnded:
		id, found := p.inflight.take(ev.CallUUID)
		if !found {
			// POCSAG emits terminator-only events; synthesise a row so the
			// SSE stream stays consistent with the DB. Other modes arrive
			// without a start only when the parser boots mid-stream; the
			// ledger miss is worth a warn log.
			if ev.Mode == mmdvmhost.ModePOCSAG {
				newID, err := p.repo.InsertStart(ctx, toRepoStart(ev))
				if err != nil {
					p.log.Warn("insert pocsag start", "err", err)
					return
				}
				id = newID
				if err := p.repo.UpsertHeard(ctx, ev.Mode, ev.SrcCallsign, id, ev.StartedAt); err != nil {
					p.log.Warn("upsert heard on pocsag", "err", err)
				}
			} else {
				p.log.Warn("end without start", "uuid", ev.CallUUID, "mode", ev.Mode)
				return
			}
		}
		ended := time.Time{}
		if ev.EndedAt != nil {
			ended = *ev.EndedAt
		} else {
			ended = ev.StartedAt
		}
		if err := p.repo.FinishCall(ctx, id, ended, toRepoFinish(ev)); err != nil {
			p.log.Warn("finish call", "err", err, "id", id)
		}
		p.channel.Publish("call.ended", callEndedJSON(id, ev))

	default:
		p.log.Debug("unknown parser event kind", "kind", ev.Kind)
	}
}

// toRepoStart narrows the parser's fat event down to the start-only fields
// the DB layer accepts. The shape difference is deliberate: mmdvmhost
// defines the ingestion union, repo defines the persistence contract, and
// this adapter is the only place that knows both.
func toRepoStart(ev mmdvmhost.CallEvent) repo.CallEvent {
	out := repo.CallEvent{
		Mode:        ev.Mode,
		SrcCallsign: ev.SrcCallsign,
		SrcID:       ev.SrcID,
		Source:      ev.Source,
		Started:     ev.StartedAt,
	}
	if ev.Slot != nil {
		slot := int64(*ev.Slot)
		out.Slot = &slot
	}
	if ev.DstTarget != "" {
		dst := ev.DstTarget
		out.DstTarget = &dst
	}
	if ev.Alias != "" {
		alias := ev.Alias
		out.Alias = &alias
	}
	return out
}

func toRepoFinish(ev mmdvmhost.CallEvent) repo.FinishMetrics {
	out := repo.FinishMetrics{
		BERPct:  ev.BER_pct,
		LossPct: ev.Loss_pct,
	}
	if ev.RSSI_dBm != nil {
		v := int64(*ev.RSSI_dBm)
		out.RSSIDbm = &v
	}
	return out
}

// uuidLedger is the CallUUID -> DB row-id correlator. Guarded by a mutex
// because the pipeline runs on a single consumer goroutine today but the
// package is shared with the HTTP handler goroutines for future use.
// Access is linearised, so a map is plenty.
type uuidLedger struct {
	cap   int
	mu    sync.Mutex
	byID  map[string]int64
	order []string
}

func newUUIDLedger(capacity int) *uuidLedger {
	if capacity <= 0 {
		capacity = 1000
	}
	return &uuidLedger{
		cap:   capacity,
		byID:  make(map[string]int64, capacity),
		order: make([]string, 0, capacity),
	}
}

func (l *uuidLedger) put(uuid string, id int64) {
	if uuid == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, exists := l.byID[uuid]; exists {
		l.byID[uuid] = id
		return
	}
	if len(l.byID) >= l.cap && len(l.order) > 0 {
		oldest := l.order[0]
		l.order = l.order[1:]
		delete(l.byID, oldest)
	}
	l.byID[uuid] = id
	l.order = append(l.order, uuid)
}

func (l *uuidLedger) take(uuid string) (int64, bool) {
	if uuid == "" {
		return 0, false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	id, ok := l.byID[uuid]
	if !ok {
		return 0, false
	}
	delete(l.byID, uuid)
	for i, u := range l.order {
		if u == uuid {
			l.order = append(l.order[:i], l.order[i+1:]...)
			break
		}
	}
	return id, true
}

// callStartedJSON / callEndedJSON match the wire shape the dashboard
// expects. Kept close to the pipeline so a change to the SSE schema travels
// through a single file along with the producers.
type callStartedPayload struct {
	UUID      string `json:"uuid"`
	Mode      string `json:"mode"`
	Slot      *int   `json:"slot,omitempty"`
	Src       string `json:"src"`
	SrcID     *int64 `json:"src_id,omitempty"`
	Dst       string `json:"dst,omitempty"`
	Source    string `json:"source"`
	StartedAt int64  `json:"started_at"`
	Alias     string `json:"alias,omitempty"`
}

type callEndedPayload struct {
	ID         int64    `json:"id,omitempty"`
	UUID       string   `json:"uuid"`
	DurationMs *int64   `json:"duration_ms,omitempty"`
	BERPct     *float64 `json:"ber_pct,omitempty"`
	RSSIDbm    *int     `json:"rssi_dbm,omitempty"`
	LossPct    *float64 `json:"loss_pct,omitempty"`
	EndedAt    int64    `json:"ended_at"`
}

func callStartedJSON(ev mmdvmhost.CallEvent) callStartedPayload {
	return callStartedPayload{
		UUID:      ev.CallUUID,
		Mode:      ev.Mode,
		Slot:      ev.Slot,
		Src:       ev.SrcCallsign,
		SrcID:     ev.SrcID,
		Dst:       ev.DstTarget,
		Source:    ev.Source,
		StartedAt: ev.StartedAt.UTC().UnixMilli(),
		Alias:     ev.Alias,
	}
}

func callEndedJSON(id int64, ev mmdvmhost.CallEvent) callEndedPayload {
	p := callEndedPayload{
		ID:         id,
		UUID:       ev.CallUUID,
		DurationMs: ev.DurationMs,
		BERPct:     ev.BER_pct,
		RSSIDbm:    ev.RSSI_dBm,
		LossPct:    ev.Loss_pct,
	}
	if ev.EndedAt != nil {
		p.EndedAt = ev.EndedAt.UTC().UnixMilli()
	} else {
		p.EndedAt = ev.StartedAt.UTC().UnixMilli()
	}
	return p
}
