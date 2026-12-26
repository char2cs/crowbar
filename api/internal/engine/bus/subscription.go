package bus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	buslog "github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/track"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

const catchUpRetry = time.Second

type subscription struct {
	name       string
	seen       map[string]int64
	track      track.Delivery
	sources    []string
	log        *buslog.Log
	gauge      *signal.Gauge
	clock      port.Clock
	feed       *fanout.Subscriber
	dispatcher *partition.Dispatcher[event.Fact]
}

func newSubscription(
	name string,
	from map[string]int64,
	tracker track.Delivery,
	feed *fanout.Subscriber,
	b *Bus,
	handler func(ctx context.Context, fact event.Fact) error,
) (
	sub *subscription,
) {
	seen := make(map[string]int64, len(from))
	maps.Copy(seen, from)
	sub = &subscription{
		name:    name,
		seen:    seen,
		track:   tracker,
		sources: b.sources,
		log:     b.log,
		gauge:   b.gauge,
		clock:   b.clock,
		feed:    feed,
	}
	sub.dispatcher = partition.NewDispatcher(outcomeOf(name, handler), b.bridge, sub.settle, b.clock.After, b.gauge)
	return sub
}

func (s *subscription) run(
	ctx context.Context,
) error {
	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error { return s.dispatcher.Run(groupCtx) })
	group.Go(func() error { return s.pump(groupCtx) })
	return ignoreStop(group.Wait())
}

func (s *subscription) pump(
	ctx context.Context,
) error {
	for {
		err := s.cycle(ctx)
		if !errors.Is(err, fanout.ErrResync) {
			return err
		}
	}
}

func (s *subscription) cycle(
	ctx context.Context,
) error {
	if err := s.catchUp(ctx); err != nil {
		if waitErr := s.retryLater(ctx, err); waitErr != nil {
			return waitErr
		}
		return fanout.ErrResync
	}
	return s.follow(ctx)
}

func (s *subscription) retryLater(
	ctx context.Context,
	cause error,
) error {
	slog.ErrorContext(ctx, "bus: catch up", "subscriber", s.name, "err", cause)
	select {
	case <-ctx.Done():
		return fmt.Errorf("bus: subscription %s: %w", s.name, ctx.Err())
	case <-s.clock.After(catchUpRetry):
		return nil
	}
}

func (s *subscription) catchUp(
	ctx context.Context,
) error {
	for _, source := range s.sources {
		if err := s.catchUpSource(ctx, source); err != nil {
			return err
		}
	}
	return nil
}

func (s *subscription) catchUpSource(
	ctx context.Context,
	source string,
) error {
	for {
		batch, err := s.log.Read(ctx, page.Query{Source: source, After: s.seen[source], Limit: readPage})
		if err != nil {
			return fmt.Errorf("bus: catch up %s: %w", s.name, err)
		}
		for _, marker := range batch.Resync {
			s.submit(event.Fact{Name: event.Resync, Source: marker.Source, Space: marker.Space, Target: marker.Space})
		}
		if err := s.submitRows(batch.Facts); err != nil {
			return err
		}
		advanced := batch.Next > s.seen[source]
		s.track.Skip(ctx, source, batch.Next)
		s.seen[source] = max(s.seen[source], batch.Next)
		if !advanced {
			return nil
		}
	}
}

func (s *subscription) submitRows(
	rows []journal.LogFact,
) error {
	for _, row := range rows {
		fact, _, err := decodeFact(row.Payload)
		if err != nil {
			return fmt.Errorf("bus: catch up %s: %s/%d: %w", s.name, row.Source, row.Seq, err)
		}
		fact.Source, fact.Seq = row.Source, row.Seq
		s.submit(fact)
	}
	return nil
}

func (s *subscription) follow(
	ctx context.Context,
) error {
	for {
		live, err := s.feed.Next(ctx)
		if err != nil {
			return fmt.Errorf("bus: follow %s: %w", s.name, err)
		}
		err = s.accept(live)
		s.feed.Settled()
		if err != nil {
			return err
		}
	}
}

func (s *subscription) accept(
	live fanout.Event,
) error {
	fact, err := parsedOf(live)
	if err != nil {
		return fmt.Errorf("bus: follow %s: %w", s.name, err)
	}
	if live.Merged {
		fact.Payload, err = lookAgain(fact.Payload)
		if err != nil {
			return fmt.Errorf("bus: follow %s: %w", s.name, err)
		}
	}
	if live.Replaceable {
		s.dispatcher.SubmitReplaceable(partition.Key{Subscriber: s.name, Target: fact.Target}, fact)
		return nil
	}
	if live.Seq == 0 {
		s.submit(fact)
		return nil
	}
	if live.Seq <= s.seen[live.Source] {
		return nil
	}
	fact.Source, fact.Seq = live.Source, live.Seq
	s.seen[live.Source] = live.Seq
	s.submit(fact)
	return nil
}

func parsedOf(
	live fanout.Event,
) (
	event.Fact,
	error,
) {
	if live.Parsed != nil {
		return live.Parsed()
	}
	fact, _, err := decodeFact(live.Payload)
	return fact, err
}

func lookAgain(
	merged json.RawMessage,
) (
	payload json.RawMessage,
	err error,
) {
	var latest struct {
		Revision json.RawMessage `json:"revision"`
	}
	if err := json.Unmarshal(merged, &latest); err != nil {
		return nil, fmt.Errorf("bus: merged signal: %w", err)
	}
	payload, err = json.Marshal(latest)
	if err != nil {
		return nil, fmt.Errorf("bus: merged signal: %w", err)
	}
	return payload, nil
}

func (s *subscription) submit(
	fact event.Fact,
) {
	if fact.Seq > 0 {
		s.track.Submit(fact.Source, fact.Seq)
	}
	s.dispatcher.Submit(partition.Key{Subscriber: s.name, Target: fact.Target}, fact)
}

func outcomeOf(
	subscriber string,
	handler func(ctx context.Context, fact event.Fact) error,
) partition.Handler[event.Fact] {
	return func(
		ctx context.Context,
		_ partition.Key,
		fact event.Fact,
	) partition.Outcome {
		err := handler(ctx, fact)
		if err == nil {
			return partition.Acknowledged
		}
		if !signalled(fact) {
			return partition.Failed
		}
		slog.ErrorContext(ctx, "bus: signal handler", "subscriber", subscriber, "name", fact.Name, "target", fact.Target, "err", err)
		return partition.Acknowledged
	}
}

func signalled(
	fact event.Fact,
) bool {
	return fact.Seq == 0 && fact.Name != event.Resync
}

func (s *subscription) settle(
	ctx context.Context,
	fact event.Fact,
) {
	if fact.Seq == 0 {
		return
	}
	s.track.Settle(ctx, fact.Source, fact.Seq)
}
