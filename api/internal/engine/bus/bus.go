package bus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domaintrace "github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	buslog "github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/outbox"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/track"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

const (
	presenceSource    = "presence"
	threadSource      = "agents"
	relayInterval     = 50 * time.Millisecond
	retentionInterval = time.Hour
	liveCapacity      = 4096
	readPage          = 500
	revisionBase      = 10
)

var (
	ErrSignal = problem.New(problem.InvalidArgument, "bus: a signal is not a fact")
	ErrClosed = problem.New(problem.Unavailable, "bus: closed")
)

type Bus struct {
	bridge  *bridge
	log     *buslog.Log
	cursors port.Log
	relay   *outbox.Relay
	live    *fanout.Registry
	gauge   *signal.Gauge
	signals *signal.Queue
	clock   port.Clock
	write   func(ctx context.Context, tx any, fact []byte) error
	sources []string

	presenceMu   sync.Mutex
	presenceLast int64

	mu     sync.Mutex
	closed bool
	stops  []context.CancelFunc
	group  errgroup.Group
}

func New(
	log port.Log,
	letters port.DeadLetters,
	spaces port.Spaces,
	sources map[string]port.Source,
	write func(ctx context.Context, tx any, fact []byte) error,
	clock port.Clock,
) (
	bus *Bus,
) {
	busLog := buslog.New(log, spaces)
	gauge := signal.NewGauge()
	live := fanout.NewRegistry(gauge)
	link := &bridge{log: busLog, live: live, deadletters: deadletter.New(letters, clock)}
	bus = &Bus{
		bridge:  link,
		log:     busLog,
		cursors: log,
		relay:   outbox.New(link, link, sources),
		live:    live,
		gauge:   gauge,
		signals: signal.NewQueue(gauge),
		clock:   clock,
		write:   write,
		sources: sourceNames(sources),
	}
	bus.spawn(context.Background(), bus.relayLoop)
	bus.spawn(context.Background(), bus.retentionLoop)
	bus.spawn(context.Background(), bus.signalLoop)
	return bus
}

func (b *Bus) Track() (
	done func(),
) {
	b.gauge.Begin()
	return func() { b.gauge.End(1) }
}

func (b *Bus) Publish(
	ctx context.Context,
	tx any,
	fact event.Fact,
) error {
	if fact.Name.IsSignal() {
		return fmt.Errorf("bus: publish %s: %w", fact.Name, ErrSignal)
	}
	raw, err := encodeFact(fact, b.clock.Now())
	if err != nil {
		return fmt.Errorf("bus: publish %s: %w", fact.Name, err)
	}
	if err := b.write(ctx, tx, raw); err != nil {
		return fmt.Errorf("bus: publish %s: %w", fact.Name, err)
	}
	return nil
}

func (b *Bus) Append(
	ctx context.Context,
	fact event.Fact,
) error {
	if fact.Name.IsSignal() {
		return fmt.Errorf("bus: append %s: %w", fact.Name, ErrSignal)
	}
	b.presenceMu.Lock()
	defer b.presenceMu.Unlock()
	now := b.clock.Now()
	raw, err := encodeFact(fact, now)
	if err != nil {
		return fmt.Errorf("bus: append %s: %w", fact.Name, err)
	}
	b.presenceLast = max(b.presenceLast+1, now.UnixNano())
	row := journal.LogFact{
		Source:  presenceSource,
		Seq:     b.presenceLast,
		ID:      fact.ID,
		Name:    string(fact.Name),
		Payload: raw,
		Created: now,
	}
	return b.bridge.record(ctx, row)
}

func (b *Bus) Signal(
	sig event.Signal,
) {
	b.signals.Push(signal.Signal{
		Kind:     string(sig.Name),
		Target:   sig.Target,
		Revision: int64(sig.Revision & math.MaxInt64),
		Payload:  sig.Payload,
	})
}

func (b *Bus) Subscribe(
	ctx context.Context,
	subscriber string,
	from map[string]int64,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	return b.subscribe(ctx, subscriber, from, track.Untracked(), handler)
}

func (b *Bus) Follow(
	ctx context.Context,
	subscriber string,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	if subscriber == "" {
		return fmt.Errorf("bus: follow: subscriber name: %w", problem.ErrInvalidArgument)
	}
	from := make(map[string]int64, len(b.sources))
	for _, source := range b.sources {
		seq, err := b.cursors.Cursor(ctx, subscriber, source)
		if err != nil {
			return fmt.Errorf("bus: follow %s: %w", subscriber, err)
		}
		from[source] = seq
	}
	return b.subscribe(ctx, subscriber, from, track.New(subscriber, from, b.cursors), handler)
}

func (b *Bus) subscribe(
	ctx context.Context,
	subscriber string,
	from map[string]int64,
	tracker track.Delivery,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	if subscriber == "" {
		return fmt.Errorf("bus: subscribe: subscriber name: %w", problem.ErrInvalidArgument)
	}
	feed, err := b.live.Subscribe(acceptAll, liveCapacity)
	if err != nil {
		return fmt.Errorf("bus: subscribe %s: %w", subscriber, err)
	}
	sub := newSubscription(subscriber, from, tracker, feed, b, handler)
	run := func(subCtx context.Context) error {
		defer feed.Close()
		return sub.run(subCtx)
	}
	if err := b.launch(ctx, run); err != nil {
		feed.Close()
		return err
	}
	return nil
}

func (b *Bus) Drain(
	ctx context.Context,
) error {
	if err := b.relay.Drain(ctx); err != nil {
		return fmt.Errorf("bus: drain: %w", err)
	}
	return nil
}

func (b *Bus) Head(
	ctx context.Context,
) (
	heads journal.Cursor,
	err error,
) {
	heads = make(journal.Cursor, len(b.sources))
	for _, source := range b.sources {
		heads[source], err = b.log.Head(ctx, source)
		if err != nil {
			return nil, fmt.Errorf("bus: head: %w", err)
		}
	}
	return heads, nil
}

func (b *Bus) Offset(
	ctx context.Context,
) (
	offset int64,
	err error,
) {
	offset, err = b.log.Head(ctx, threadSource)
	if err != nil {
		return 0, fmt.Errorf("bus: offset: %w", err)
	}
	return offset, nil
}

func (b *Bus) Close() error {
	b.mu.Lock()
	b.closed = true
	stops := b.stops
	b.stops = nil
	b.mu.Unlock()
	for _, stop := range stops {
		stop()
	}
	if err := b.group.Wait(); err != nil {
		return fmt.Errorf("bus: close: %w", err)
	}
	return nil
}

func (b *Bus) launch(
	parent context.Context,
	run func(ctx context.Context) error,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrClosed
	}
	b.spawn(parent, run)
	return nil
}

func (b *Bus) spawn(
	parent context.Context,
	run func(ctx context.Context) error,
) {
	ctx, stop := context.WithCancel(parent)
	b.stops = append(b.stops, stop)
	b.group.Go(func() error {
		defer stop()
		return run(ctx)
	})
}

func (b *Bus) relayLoop(
	ctx context.Context,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-b.clock.After(relayInterval):
		}
		if err := b.Drain(ctx); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "bus: relay", "err", err)
		}
	}
}

func (b *Bus) retentionLoop(
	ctx context.Context,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-b.clock.After(retentionInterval):
		}
		if err := b.log.Retain(ctx, b.clock.Now()); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "bus: retention", "err", err)
		}
	}
}

func (b *Bus) signalLoop(
	ctx context.Context,
) error {
	defer b.signals.Close()
	for {
		sig, err := b.signals.Next(ctx)
		if err != nil {
			return ignoreStop(err)
		}
		b.fanOutSignal(ctx, sig)
		b.gauge.End(1)
	}
}

func (b *Bus) fanOutSignal(
	ctx context.Context,
	sig signal.Signal,
) {
	payload, err := signalPayload(sig)
	if err != nil {
		slog.ErrorContext(ctx, "bus: signal payload", "kind", sig.Kind, "err", err)
		return
	}
	fact := event.Fact{Name: event.Name(sig.Kind), Target: sig.Target, Payload: payload}
	raw, err := encodeFact(fact, b.clock.Now())
	if err != nil {
		slog.ErrorContext(ctx, "bus: signal", "kind", sig.Kind, "err", err)
		return
	}
	b.live.Publish(fanout.Event{
		Name:        sig.Kind,
		Space:       sig.Space,
		Target:      sig.Target,
		Payload:     raw,
		Replaceable: sig.Kind == string(event.FsChanged) && len(sig.Payload) == 0,
	})
}

func signalPayload(
	sig signal.Signal,
) (
	payload json.RawMessage,
	err error,
) {
	fields := map[string]json.RawMessage{}
	if len(sig.Payload) > 0 {
		if err := json.Unmarshal(sig.Payload, &fields); err != nil {
			return nil, fmt.Errorf("bus: signal %s: decode payload: %w", sig.Kind, err)
		}
	}
	if fields == nil {
		return nil, fmt.Errorf("bus: signal %s: payload is not an object: %w", sig.Kind, problem.ErrInvalidArgument)
	}
	fields["revision"] = strconv.AppendInt(nil, sig.Revision, revisionBase)
	payload, err = json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("bus: signal %s: encode payload: %w", sig.Kind, err)
	}
	return payload, nil
}

func acceptAll(
	fanout.Event,
) bool {
	return true
}

func sourceNames(
	sources map[string]port.Source,
) (
	names []string,
) {
	names = []string{presenceSource}
	for name := range sources {
		names = append(names, name)
	}
	return names
}

func encodeFact(
	fact event.Fact,
	created time.Time,
) (
	raw []byte,
	err error,
) {
	return json.Marshal(struct {
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		Target    string          `json:"target,omitempty"`
		Space     string          `json:"space,omitempty"`
		Payload   json.RawMessage `json:"payload,omitempty"`
		Trace     string          `json:"trace,omitempty"`
		Causation []string        `json:"causation,omitempty"`
		Created   time.Time       `json:"created"`
	}{
		ID:        fact.ID,
		Name:      string(fact.Name),
		Target:    fact.Target,
		Space:     fact.Space,
		Payload:   fact.Payload,
		Trace:     fact.Trace.String(),
		Causation: fact.Causation.Links(),
		Created:   created,
	})
}

func decodeFact(
	raw []byte,
) (
	fact event.Fact,
	created time.Time,
	err error,
) {
	var wire struct {
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		Target    string          `json:"target"`
		Space     string          `json:"space"`
		Payload   json.RawMessage `json:"payload"`
		Trace     string          `json:"trace"`
		Causation []string        `json:"causation"`
		Created   time.Time       `json:"created"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return event.Fact{}, time.Time{}, fmt.Errorf("bus: decode fact: %w", err)
	}
	causation := event.Causation{}
	for _, link := range wire.Causation {
		causation, err = causation.Append(link)
		if err != nil {
			return event.Fact{}, time.Time{}, fmt.Errorf("bus: decode fact: causation: %w", err)
		}
	}
	return event.Fact{
		ID:        wire.ID,
		Name:      event.Name(wire.Name),
		Target:    wire.Target,
		Space:     wire.Space,
		Payload:   wire.Payload,
		Trace:     domaintrace.ID(wire.Trace),
		Causation: causation,
	}, wire.Created, nil
}

func ignoreStop(
	err error,
) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
