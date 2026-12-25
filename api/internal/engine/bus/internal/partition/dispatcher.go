package partition

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/partition/internal/queue"
	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/signal"
)

type Dispatcher[E any] struct {
	handler Handler[E]
	sink    Sink[E]
	settled func(ctx context.Context, event E)
	after   func(time.Duration) <-chan time.Time
	gauge   *signal.Gauge
	queues  *queue.Queue[Key, E]
}

func NewDispatcher[E any](
	handler Handler[E],
	sink Sink[E],
	settled func(ctx context.Context, event E),
	after func(time.Duration) <-chan time.Time,
	gauge *signal.Gauge,
) *Dispatcher[E] {
	return &Dispatcher[E]{
		handler: handler,
		sink:    sink,
		settled: settled,
		after:   after,
		gauge:   gauge,
		queues:  queue.New[Key, E](gauge),
	}
}

func (d *Dispatcher[E]) Submit(
	key Key,
	event E,
) {
	d.queues.Add(key, event)
}

func (d *Dispatcher[E]) SubmitReplaceable(
	key Key,
	event E,
) {
	d.queues.AddReplaceable(key, event)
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
	key, ok := d.queues.NextStart()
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
	case <-d.queues.Ready():
		return true
	}
}

func (d *Dispatcher[E]) finish(
	ctx context.Context,
	group *errgroup.Group,
) error {
	err := group.Wait()
	d.queues.Discard()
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
		event, ok := d.queues.Take(key)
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
	delays := queue.Delays()
	for attempt := 0; ; attempt++ {
		if d.handler(ctx, key, event) == Acknowledged {
			return nil
		}
		if attempt == len(delays) {
			return d.bury(ctx, key, event)
		}
		if err := d.awaitRetry(ctx, key, delays[attempt]); err != nil {
			return err
		}
	}
}

func (d *Dispatcher[E]) awaitRetry(
	ctx context.Context,
	key Key,
	delay time.Duration,
) error {
	d.queues.Park(key)
	defer d.queues.Unpark(key)
	select {
	case <-ctx.Done():
		return fmt.Errorf("partition: retry wait: %w", ctx.Err())
	case <-d.after(delay):
		return nil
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
