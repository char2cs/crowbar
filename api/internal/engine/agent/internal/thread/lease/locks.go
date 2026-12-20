package lease

import (
	"context"
	"fmt"
	"sync"
)

type Locks struct {
	mu    sync.Mutex
	slots map[string]*liveLockSlot
}

func NewLocks() *Locks {
	return &Locks{slots: map[string]*liveLockSlot{}}
}

func (l *Locks) Lock(
	ctx context.Context,
	threadID string,
) (
	unlock func(),
	err error,
) {
	slot := l.retain(threadID)
	select {
	case slot.token <- struct{}{}:
		return sync.OnceFunc(func() {
			<-slot.token
			l.release(threadID, slot)
		}), nil
	case <-ctx.Done():
		l.release(threadID, slot)
		return nil, fmt.Errorf("thread: lock %s: %w", threadID, ctx.Err())
	}
}

func (l *Locks) retain(
	threadID string,
) *liveLockSlot {
	l.mu.Lock()
	defer l.mu.Unlock()
	slot, ok := l.slots[threadID]
	if !ok {
		slot = &liveLockSlot{token: make(chan struct{}, 1)}
		l.slots[threadID] = slot
	}
	slot.refs++
	return slot
}

func (l *Locks) release(
	threadID string,
	slot *liveLockSlot,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	slot.refs--
	if slot.refs == 0 {
		delete(l.slots, threadID)
	}
}
