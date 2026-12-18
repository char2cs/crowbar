package join

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const readTask = "stream.read"

type Read interface {
	Subscribe(ctx context.Context, scope scope.Scope, src read.Reader, join Join) (err error)
	Wait()
}

type reads struct {
	done    <-chan struct{}
	mu      sync.Mutex
	flights map[string][]chan read.Outcome
	tasks   sync.WaitGroup
}

func NewRead(
	done <-chan struct{},
) Read {
	return &reads{done: done, flights: map[string][]chan read.Outcome{}}
}

func (r *reads) Subscribe(
	ctx context.Context,
	scope scope.Scope,
	src read.Reader,
	join Join,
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

func (r *reads) Wait() {
	r.tasks.Wait()
}

func (r *reads) read(
	ctx context.Context,
	scope scope.Scope,
	src read.Reader,
) (
	snap read.Snapshot,
	err error,
) {
	answer := make(chan read.Outcome, 1)
	r.enqueue(ctx, scope, src, answer)
	select {
	case out := <-answer:
		return out.Snap, out.Err
	case <-ctx.Done():
		return read.Snapshot{}, fmt.Errorf("stream: read %s: %w", scope, ctx.Err())
	}
}

func (r *reads) enqueue(
	ctx context.Context,
	scope scope.Scope,
	src read.Reader,
	answer chan read.Outcome,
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

func (r *reads) fly(
	ctx context.Context,
	scope scope.Scope,
	src read.Reader,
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
			answer <- read.Outcome{Snap: snap, Err: err}
		}
	}
}

func (r *reads) next(
	scope scope.Scope,
) (
	batch []chan read.Outcome,
) {
	name := scope.String()
	r.mu.Lock()
	defer r.mu.Unlock()
	batch = r.flights[name]
	if len(batch) == 0 {
		delete(r.flights, name)
		return nil
	}
	r.flights[name] = []chan read.Outcome{}
	return batch
}

func readSafely(
	ctx context.Context,
	src read.Reader,
	key string,
) (
	snap read.Snapshot,
	err error,
) {
	defer safego.RecoverFn(readTask, func(recovered any) {
		err = fmt.Errorf("stream: read panicked: %v", recovered)
	})
	return src.Read(ctx, key)
}
