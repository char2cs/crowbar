package trace

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Cancels struct {
	mu      sync.Mutex
	next    int
	pending map[domain.TraceID]map[int]context.CancelCauseFunc
}

func (c *Cancels) Scope(
	ctx context.Context,
) (
	scoped context.Context,
	done func(),
) {
	trace, found := Of(ctx)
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

func (c *Cancels) add(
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

func (c *Cancels) remove(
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

func (c *Cancels) Fail(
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

func (c *Cancels) snapshot(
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
