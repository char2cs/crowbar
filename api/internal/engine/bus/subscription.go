package bus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/fanout"
	buslog "github.com/char2cs/crowbar/api/internal/engine/bus/internal/log"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

const catchUpRetry = time.Second

type subscription struct {
	name       string
	seen       map[string]int64
	progress   *progress
	cursors    port.Log
	durable    bool
	sources    []string
	log        *buslog.Log
	gauge      *signal.Gauge
	clock      partition.Clock
	feed       *fanout.Subscriber
	dispatcher *partition.Dispatcher[event.Fact]
}

func newSubscription(
	name string,
	from map[string]int64,
	durable bool,
	feed *fanout.Subscriber,
	b *Bus,
	handler func(ctx context.Context, fact event.Fact) error,
) *subscription {
	seen := make(map[string]int64, len(from))
	maps.Copy(seen, from)
	sub := &subscription{
		name:     name,
		seen:     seen,
		progress: newProgress(from),
		cursors:  b.cursors,
		durable:  durable,
		sources:  b.sources,
		log:      b.log,
		gauge:    b.gauge,
		clock:    b.clock,
		feed:     feed,
	}
	sub.dispatcher = partition.NewDispatcher(outcomeOf(handler), b.bridge, sub.settle, b.clock, b.gauge)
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
		batch, err := s.log.Read(ctx, buslog.Query{Source: source, After: s.seen[source], Limit: readPage})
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
		s.skipTo(ctx, source, batch.Next)
		s.seen[source] = max(s.seen[source], batch.Next)
		if !advanced {
			return nil
		}
	}
}

func (s *subscription) submitRows(
	rows []port.Fact,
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
	fact, _, err := decodeFact(live.Payload)
	if err != nil {
		return fmt.Errorf("bus: follow %s: %w", s.name, err)
	}
	if fact.Name.IsSignal() {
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

func (s *subscription) submit(
	fact event.Fact,
) {
	if s.durable && fact.Seq > 0 {
		s.progress.submit(fact.Source, fact.Seq)
	}
	s.dispatcher.Submit(partition.Key{Subscriber: s.name, Target: fact.Target}, fact)
}

func outcomeOf(
	handler func(ctx context.Context, fact event.Fact) error,
) partition.Handler[event.Fact] {
	return func(
		ctx context.Context,
		_ partition.Key,
		fact event.Fact,
	) partition.Outcome {
		err := handler(ctx, fact)
		if err == nil || fact.Name.IsSignal() {
			return partition.Acknowledged
		}
		return partition.Failed
	}
}

func (s *subscription) settle(
	ctx context.Context,
	fact event.Fact,
) {
	if !s.durable || fact.Seq == 0 {
		return
	}
	if cursor, moved := s.progress.settle(fact.Source, fact.Seq); moved {
		s.persist(ctx, fact.Source, cursor)
	}
}

func (s *subscription) skipTo(
	ctx context.Context,
	source string,
	next int64,
) {
	if !s.durable {
		return
	}
	if cursor, moved := s.progress.skip(source, next); moved {
		s.persist(ctx, source, cursor)
	}
}

func (s *subscription) persist(
	ctx context.Context,
	source string,
	seq int64,
) {
	if err := s.cursors.Advance(ctx, s.name, source, seq); err != nil {
		slog.ErrorContext(ctx, "bus: advance cursor", "subscriber", s.name, "source", source, "err", err)
	}
}
