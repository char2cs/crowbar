package exclusion

import (
	"context"
	"fmt"
	"sync"
)

type locking struct {
	mu    sync.Mutex
	slots map[string]*lockSlot
}

func NewLocks() Locks {
	return &locking{slots: map[string]*lockSlot{}}
}

func (l *locking) Lock(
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

func (l *locking) retain(
	threadID string,
) *lockSlot {
	l.mu.Lock()
	defer l.mu.Unlock()
	slot, ok := l.slots[threadID]
	if !ok {
		slot = &lockSlot{token: make(chan struct{}, 1)}
		l.slots[threadID] = slot
	}
	slot.refs++
	return slot
}

func (l *locking) release(
	threadID string,
	slot *lockSlot,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	slot.refs--
	if slot.refs == 0 {
		delete(l.slots, threadID)
	}
}
