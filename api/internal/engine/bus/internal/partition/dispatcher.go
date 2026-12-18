package partition

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

type Dispatcher[E any] struct {
	handler Handler[E]
	sink    Sink[E]
	settled func(ctx context.Context, event E)
	clock   Clock
	gauge   *signal.Gauge
	queues  *queues[E]
}

func NewDispatcher[E any](
	handler Handler[E],
	sink Sink[E],
	settled func(ctx context.Context, event E),
	clock Clock,
	gauge *signal.Gauge,
) *Dispatcher[E] {
	return &Dispatcher[E]{
		handler: handler,
		sink:    sink,
		settled: settled,
		clock:   clock,
		gauge:   gauge,
		queues:  newQueues[E](gauge),
	}
}

func (d *Dispatcher[E]) Submit(
	key Key,
	event E,
) {
	d.queues.add(key, event)
}

func (d *Dispatcher[E]) Run(
	ctx context.Context,
) error {
	group, groupCtx := errgroup.WithContext(ctx)
	for {
		if d.startNext(groupCtx, group) {
			continue
		}
		if !d.awaitWork(groupCtx) {
			return d.finish(ctx, group)
		}
	}
}

func (d *Dispatcher[E]) startNext(
	ctx context.Context,
	group *errgroup.Group,
) bool {
	key, ok := d.queues.nextStart()
	if !ok {
		return false
	}
	group.Go(func() error { return d.drain(ctx, key) })
	return true
}

func (d *Dispatcher[E]) awaitWork(
	ctx context.Context,
) bool {
	select {
	case <-ctx.Done():
		return false
	case <-d.queues.ready:
		return true
	}
}

func (d *Dispatcher[E]) finish(
	ctx context.Context,
	group *errgroup.Group,
) error {
	err := group.Wait()
	d.queues.discard()
	if err != nil {
		return err
	}
	return fmt.Errorf("partition: run: %w", ctx.Err())
}

func (d *Dispatcher[E]) drain(
	ctx context.Context,
	key Key,
) error {
	for {
		event, ok := d.queues.take(key)
		if !ok {
			return nil
		}
		err := d.deliver(ctx, key, event)
		if err == nil {
			d.settled(ctx, event)
		}
		d.gauge.End(1)
		if err != nil {
			return err
		}
	}
}

func (d *Dispatcher[E]) deliver(
	ctx context.Context,
	key Key,
	event E,
) error {
	delays := retryDelays()
	for attempt := 0; ; attempt++ {
		if d.handler(ctx, key, event) == Acknowledged {
			return nil
		}
		if attempt == len(delays) {
			return d.bury(ctx, key, event)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("partition: retry wait: %w", ctx.Err())
		case <-d.clock.After(delays[attempt]):
		}
	}
}

func (d *Dispatcher[E]) bury(
	ctx context.Context,
	key Key,
	event E,
) error {
	if err := d.sink.Dead(ctx, key, event); err != nil {
		return fmt.Errorf("partition: dead letter %s/%s: %w", key.Subscriber, key.Target, err)
	}
	return nil
}
