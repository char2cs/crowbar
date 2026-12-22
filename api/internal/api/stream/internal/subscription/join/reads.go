package join

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const readTask = "stream.read"

type Reads struct {
	done    <-chan struct{}
	mu      sync.Mutex
	flights map[string][]chan topic.Outcome
	tasks   sync.WaitGroup
}

func NewRead(
	done <-chan struct{},
) *Reads {
	return &Reads{done: done, flights: map[string][]chan topic.Outcome{}}
}

func (r *Reads) Start(
	ctx context.Context,
	scope subscription.Scope,
	src topic.Source,
	join *Join,
) (
	err error,
) {
	snap, err := r.read(ctx, scope, src)
	if err != nil {
		return err
	}
	if !join.Complete(snap) {
		return fmt.Errorf("stream: join %s: %w", scope, ErrOverflow)
	}
	return nil
}

func (r *Reads) Wait() {
	r.tasks.Wait()
}

func (r *Reads) read(
	ctx context.Context,
	scope subscription.Scope,
	src topic.Source,
) (
	snap topic.Snapshot,
	err error,
) {
	answer := make(chan topic.Outcome, 1)
	r.enqueue(ctx, scope, src, answer)
	select {
	case out := <-answer:
		return out.Snap, out.Err
	case <-ctx.Done():
		return topic.Snapshot{}, fmt.Errorf("stream: read %s: %w", scope, ctx.Err())
	}
}

func (r *Reads) enqueue(
	ctx context.Context,
	scope subscription.Scope,
	src topic.Source,
	answer chan topic.Outcome,
) {
	name := scope.String()
	r.mu.Lock()
	defer r.mu.Unlock()
	waiting, running := r.flights[name]
	r.flights[name] = append(waiting, answer)
	if running {
		return
	}
	r.tasks.Add(1)
	go r.fly(ctx, scope, src)
}

func (r *Reads) fly(
	ctx context.Context,
	scope subscription.Scope,
	src topic.Source,
) {
	defer r.tasks.Done()
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	go func() {
		select {
		case <-r.done:
			cancel()
		case <-ctx.Done():
		}
	}()
	for batch := r.next(scope); batch != nil; batch = r.next(scope) {
		snap, err := readSafely(ctx, src, scope.Key)
		if err != nil {
			slog.WarnContext(ctx, "stream: read snapshot", "scope", scope, "err", err)
		}
		for _, answer := range batch {
			answer <- topic.Outcome{Snap: snap, Err: err}
		}
	}
}

func (r *Reads) next(
	scope subscription.Scope,
) (
	batch []chan topic.Outcome,
) {
	name := scope.String()
	r.mu.Lock()
	defer r.mu.Unlock()
	batch = r.flights[name]
	if len(batch) == 0 {
		delete(r.flights, name)
		return nil
	}
	r.flights[name] = []chan topic.Outcome{}
	return batch
}

func readSafely(
	ctx context.Context,
	src topic.Source,
	key string,
) (
	snap topic.Snapshot,
	err error,
) {
	defer safego.RecoverFn(readTask, func(recovered any) {
		err = fmt.Errorf("stream: read panicked: %v", recovered)
	})
	return src.Read(ctx, key)
}
