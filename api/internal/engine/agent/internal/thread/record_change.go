package thread

import (
	"context"
	"sync"
)

type Change struct {
	ThreadID  string
	Record    Record
	Version   int64
	Forgotten bool
}

type recordChanges struct {
	mu        sync.RWMutex
	observers []func(context.Context, Change)
}

func (c *recordChanges) subscribe(observer func(context.Context, Change)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.observers = append(c.observers, observer)
}

func (c *recordChanges) notify(
	ctx context.Context,
	change Change,
) {
	c.mu.RLock()
	observers := c.observers
	c.mu.RUnlock()
	for _, observer := range observers {
		observer(ctx, change)
	}
}
