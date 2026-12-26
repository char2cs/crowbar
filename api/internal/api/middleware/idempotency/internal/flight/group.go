package flight

import (
	"context"
	"fmt"
	"sync"
)

type Group struct {
	mu     sync.Mutex
	active map[Key]*flight
}

func New() *Group {
	return &Group{active: make(map[Key]*flight)}
}

func (f *Group) Enter(
	ctx context.Context,
	id Key,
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

func (f *Group) releaser(
	id Key,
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

func (f *Group) take(
	id Key,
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

func (f *Group) leave(
	id Key,
	own *flight,
) {
	f.mu.Lock()
	delete(f.active, id)
	f.mu.Unlock()
	close(own.done)
}
