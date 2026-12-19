package exclusive

import (
	"context"
	"fmt"
	"sync"
)

const gateFailure = "pool: wait for exclusive run: %w"

type Gate struct {
	mu        sync.Mutex
	active    int
	exclusive bool
	drained   chan struct{}
	reopened  chan struct{}
}

func (g *Gate) Enter(
	ctx context.Context,
) (
	leave func(),
	err error,
) {
	for {
		wait := g.tryEnter()
		if wait == nil {
			return g.leave, nil
		}
		select {
		case <-wait:
		case <-ctx.Done():
			return nil, fmt.Errorf(gateFailure, ctx.Err())
		}
	}
}

func (g *Gate) tryEnter() (wait <-chan struct{}) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.exclusive {
		return g.reopened
	}
	g.active++
	return nil
}

func (g *Gate) leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.active--
	if g.active == 0 && g.drained != nil {
		close(g.drained)
		g.drained = nil
	}
}

func (g *Gate) Seal(
	ctx context.Context,
) (
	err error,
) {
	for {
		wait, drained := g.trySeal()
		if wait == nil {
			return g.await(ctx, drained)
		}
		select {
		case <-wait:
		case <-ctx.Done():
			return fmt.Errorf(gateFailure, ctx.Err())
		}
	}
}

func (g *Gate) await(
	ctx context.Context,
	drained <-chan struct{},
) (
	err error,
) {
	if drained == nil {
		return nil
	}
	select {
	case <-drained:
		return nil
	case <-ctx.Done():
		g.Open()
		return fmt.Errorf(gateFailure, ctx.Err())
	}
}

func (g *Gate) trySeal() (
	wait <-chan struct{},
	drained <-chan struct{},
) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.exclusive {
		return g.reopened, nil
	}
	g.exclusive = true
	g.reopened = make(chan struct{})
	if g.active == 0 {
		return nil, nil
	}
	g.drained = make(chan struct{})
	return nil, g.drained
}

func (g *Gate) Open() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.exclusive = false
	g.drained = nil
	close(g.reopened)
}
