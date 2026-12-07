package thread

import (
	"context"
	"fmt"
)

type LiveHolds struct {
	locks *LiveLocks
	parks *LiveParks
}

func NewLiveHolds(
	locks *LiveLocks,
	parks *LiveParks,
) *LiveHolds {
	return &LiveHolds{locks: locks, parks: parks}
}

func (h *LiveHolds) Acquire(
	ctx context.Context,
	threadID string,
) (
	hold *LiveHold,
	park context.Context,
	err error,
) {
	park, closePark := h.parks.Open(ctx, threadID)
	unlock, err := h.locks.Lock(park, threadID)
	if err != nil {
		closePark()
		return nil, nil, h.parks.Err(park, err)
	}
	return &LiveHold{holds: h, threadID: threadID, unlock: unlock, closePark: closePark}, park, nil
}

func (h *LiveHolds) Preempt(
	ctx context.Context,
	threadID string,
) (
	release func(),
	err error,
) {
	stopping := h.parks.Preempt(threadID)
	unlock, err := h.locks.Lock(ctx, threadID)
	if err != nil {
		stopping()
		return nil, fmt.Errorf("thread: hold %s: %w", threadID, err)
	}
	return func() {
		unlock()
		stopping()
	}, nil
}
