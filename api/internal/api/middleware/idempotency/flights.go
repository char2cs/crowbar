package idempotency

import (
	"context"
	"fmt"
	"sync"
)

type flights struct {
	mu     sync.Mutex
	active map[flightKey]*flight
}

func newFlights() *flights {
	return &flights{active: make(map[flightKey]*flight)}
}

func (f *flights) enter(
	ctx context.Context,
	id flightKey,
) (
	release func(),
	err error,
) {
	for {
		running, took := f.take(id)
		if took {
			return f.releaser(id, running), nil
		}
		if err = wait(ctx, running); err != nil {
			return nil, err
		}
	}
}

func (f *flights) releaser(
	id flightKey,
	own *flight,
) func() {
	return func() { f.leave(id, own) }
}

func wait(
	ctx context.Context,
	running *flight,
) error {
	select {
	case <-running.done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("idempotency: wait for key: %w", ctx.Err())
	}
}

func (f *flights) take(
	id flightKey,
) (
	current *flight,
	took bool,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	current, busy := f.active[id]
	if busy {
		return current, false
	}
	current = &flight{done: make(chan struct{})}
	f.active[id] = current
	return current, true
}

func (f *flights) leave(
	id flightKey,
	own *flight,
) {
	f.mu.Lock()
	delete(f.active, id)
	f.mu.Unlock()
	close(own.done)
}
