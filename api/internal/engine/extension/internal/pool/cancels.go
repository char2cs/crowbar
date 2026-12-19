package pool

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/trace"
)

type cancels struct {
	mu      sync.Mutex
	next    int
	pending map[trace.ID]map[int]context.CancelCauseFunc
}

func (c *cancels) scope(
	ctx context.Context,
) (
	scoped context.Context,
	done func(),
) {
	traceID, found := traceOf(ctx)
	if !found {
		return ctx, func() {}
	}
	scoped, cancel := context.WithCancelCause(ctx)
	id := c.add(traceID, cancel)
	return scoped, func() {
		c.remove(traceID, id)
		cancel(nil)
	}
}

func (c *cancels) add(
	traceID trace.ID,
	cancel context.CancelCauseFunc,
) (
	id int,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pending == nil {
		c.pending = map[trace.ID]map[int]context.CancelCauseFunc{}
	}
	if c.pending[traceID] == nil {
		c.pending[traceID] = map[int]context.CancelCauseFunc{}
	}
	c.next++
	c.pending[traceID][c.next] = cancel
	return c.next
}

func (c *cancels) remove(
	traceID trace.ID,
	id int,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.pending[traceID], id)
	if len(c.pending[traceID]) == 0 {
		delete(c.pending, traceID)
	}
}

func (c *cancels) fail(
	traceID trace.ID,
	cause error,
) (
	found bool,
) {
	calls := c.snapshot(traceID)
	for _, cancel := range calls {
		cancel(cause)
	}
	return len(calls) > 0
}

func (c *cancels) snapshot(
	traceID trace.ID,
) (
	calls []context.CancelCauseFunc,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cancel := range c.pending[traceID] {
		calls = append(calls, cancel)
	}
	return calls
}
