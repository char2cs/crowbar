package store

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type recordChanges struct {
	mu        sync.RWMutex
	observers []func(context.Context, record.Change)
}

func (c *recordChanges) subscribe(observer func(context.Context, record.Change)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.observers = append(c.observers, observer)
}

func (c *recordChanges) notify(
	ctx context.Context,
	change record.Change,
) {
	c.mu.RLock()
	observers := c.observers
	c.mu.RUnlock()
	for _, observer := range observers {
		observer(ctx, change)
	}
}
