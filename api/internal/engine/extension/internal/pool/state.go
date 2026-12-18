package pool

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Lane int

const (
	Slot Lane = iota
	User
	Background
)

const laneCount = int(Background) + 1

type laneState struct {
	members []*member
	waiters []*waiter
}

func (s *laneState) idle() *member {
	for _, m := range s.members {
		if !m.busy {
			return m
		}
	}
	return nil
}

func (s *laneState) popWaiter() *waiter {
	if len(s.waiters) == 0 {
		return nil
	}
	w := s.waiters[0]
	s.waiters = s.waiters[1:]
	return w
}

func (s *laneState) dequeue(w *waiter) bool {
	i := slices.Index(s.waiters, w)
	if i < 0 {
		return false
	}
	s.waiters = slices.Delete(s.waiters, i, i+1)
	return true
}

func (s *laneState) remove(m *member) {
	s.members = slices.DeleteFunc(s.members, func(other *member) bool { return other == m })
}

func (s *laneState) drain() (idle []*member) {
	for _, m := range s.members {
		if m.busy {
			continue
		}
		m.claim()
		idle = append(idle, m)
	}
	for w := s.popWaiter(); w != nil; w = s.popWaiter() {
		w.ready <- nil
	}
	s.members = nil
	return idle
}

func (s *laneState) addTo(stats Stats) Stats {
	for _, m := range s.members {
		if m.instance == nil {
			continue
		}
		stats.Instances++
		stats.Memory += m.instance.Usage().Memory
	}
	return stats
}

type member struct {
	lane     Lane
	instance Instance
	busy     bool
	parked   chan struct{}
}

func (m *member) claim() {
	if m.parked != nil {
		close(m.parked)
		m.parked = nil
	}
	m.busy = true
}

type Overflow int

const (
	Queue Overflow = iota
	Refuse
)

const gateFailure = "pool: wait for exclusive run: %w"

type gate struct {
	mu        sync.Mutex
	active    int
	exclusive bool
	drained   chan struct{}
	reopened  chan struct{}
}

func (g *gate) enter(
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

func (g *gate) tryEnter() (wait <-chan struct{}) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.exclusive {
		return g.reopened
	}
	g.active++
	return nil
}

func (g *gate) leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.active--
	if g.active == 0 && g.drained != nil {
		close(g.drained)
		g.drained = nil
	}
}

func (g *gate) seal(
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

func (g *gate) await(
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
		g.open()
		return fmt.Errorf(gateFailure, ctx.Err())
	}
}

func (g *gate) trySeal() (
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

func (g *gate) open() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.exclusive = false
	g.drained = nil
	close(g.reopened)
}

type cancels struct {
	mu      sync.Mutex
	next    int
	pending map[domain.TraceID]map[int]context.CancelCauseFunc
}

func (c *cancels) scope(
	ctx context.Context,
) (
	scoped context.Context,
	done func(),
) {
	trace, found := traceOf(ctx)
	if !found {
		return ctx, func() {}
	}
	scoped, cancel := context.WithCancelCause(ctx)
	id := c.add(trace, cancel)
	return scoped, func() {
		c.remove(trace, id)
		cancel(nil)
	}
}

func (c *cancels) add(
	trace domain.TraceID,
	cancel context.CancelCauseFunc,
) (
	id int,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pending == nil {
		c.pending = map[domain.TraceID]map[int]context.CancelCauseFunc{}
	}
	if c.pending[trace] == nil {
		c.pending[trace] = map[int]context.CancelCauseFunc{}
	}
	c.next++
	c.pending[trace][c.next] = cancel
	return c.next
}

func (c *cancels) remove(
	trace domain.TraceID,
	id int,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.pending[trace], id)
	if len(c.pending[trace]) == 0 {
		delete(c.pending, trace)
	}
}

func (c *cancels) fail(
	trace domain.TraceID,
	cause error,
) (
	found bool,
) {
	calls := c.snapshot(trace)
	for _, cancel := range calls {
		cancel(cause)
	}
	return len(calls) > 0
}

func (c *cancels) snapshot(
	trace domain.TraceID,
) (
	calls []context.CancelCauseFunc,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cancel := range c.pending[trace] {
		calls = append(calls, cancel)
	}
	return calls
}
