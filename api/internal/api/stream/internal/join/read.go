package join

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const readTask = "stream.read"

var ErrJoinOverflow = problem.New(problem.Unavailable, "stream: client fell behind while joining")

type Read struct {
	done    <-chan struct{}
	mu      sync.Mutex
	flights map[string][]chan read.ReadOutcome
	tasks   sync.WaitGroup
}

func NewRead(
	done <-chan struct{},
) *Read {
	return &Read{done: done, flights: map[string][]chan read.ReadOutcome{}}
}

func (r *Read) Subscribe(
	ctx context.Context,
	scope scope.Scope,
	src read.ReadReader,
	join *ReadJoin,
) (
	err error,
) {
	snap, err := r.read(ctx, scope, src)
	if err != nil {
		return err
	}
	if !join.Complete(snap) {
		return fmt.Errorf("stream: join %s: %w", scope, ErrJoinOverflow)
	}
	return nil
}

func (r *Read) Wait() {
	r.tasks.Wait()
}

func (r *Read) read(
	ctx context.Context,
	scope scope.Scope,
	src read.ReadReader,
) (
	snap read.ReadSnapshot,
	err error,
) {
	answer := make(chan read.ReadOutcome, 1)
	r.enqueue(ctx, scope, src, answer)
	select {
	case out := <-answer:
		return out.Snap, out.Err
	case <-ctx.Done():
		return read.ReadSnapshot{}, fmt.Errorf("stream: read %s: %w", scope, ctx.Err())
	}
}

func (r *Read) enqueue(
	ctx context.Context,
	scope scope.Scope,
	src read.ReadReader,
	answer chan read.ReadOutcome,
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

func (r *Read) fly(
	ctx context.Context,
	scope scope.Scope,
	src read.ReadReader,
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
			answer <- read.ReadOutcome{Snap: snap, Err: err}
		}
	}
}

func (r *Read) next(
	scope scope.Scope,
) (
	batch []chan read.ReadOutcome,
) {
	name := scope.String()
	r.mu.Lock()
	defer r.mu.Unlock()
	batch = r.flights[name]
	if len(batch) == 0 {
		delete(r.flights, name)
		return nil
	}
	r.flights[name] = []chan read.ReadOutcome{}
	return batch
}

func readSafely(
	ctx context.Context,
	src read.ReadReader,
	key string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	defer safego.RecoverFn(readTask, func(recovered any) {
		err = fmt.Errorf("stream: read panicked: %v", recovered)
	})
	return src.Read(ctx, key)
}
