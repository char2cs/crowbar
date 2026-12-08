package transcript

import (
	"context"
	"fmt"
	"sync"
)

type Locks struct {
	mu    sync.Mutex
	chats map[string]*lockEntry
}

func NewLocks() *Locks {
	return &Locks{chats: map[string]*lockEntry{}}
}

func (l *Locks) Lock(
	ctx context.Context,
	chatID string,
) (
	unlock func(),
	err error,
) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("transcript: lock chat %s: %w", chatID, err)
	}
	lock := l.acquire(chatID)
	select {
	case lock.held <- struct{}{}:
	case <-ctx.Done():
		l.drop(chatID, lock)
		return nil, fmt.Errorf("transcript: lock chat %s: %w", chatID, ctx.Err())
	}
	return sync.OnceFunc(func() {
		<-lock.held
		l.drop(chatID, lock)
	}), nil
}

func (l *Locks) acquire(
	chatID string,
) *lockEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	lock, ok := l.chats[chatID]
	if !ok {
		lock = &lockEntry{held: make(chan struct{}, 1)}
		l.chats[chatID] = lock
	}
	lock.refs++
	return lock
}

func (l *Locks) drop(
	chatID string,
	lock *lockEntry,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	lock.refs--
	if lock.refs == 0 {
		delete(l.chats, chatID)
	}
}
