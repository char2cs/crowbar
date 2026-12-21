package lease

import (
	"context"
	"fmt"
)

type leasing struct {
	locks Locker
	parks Parker
}

func NewHolds(
	locks Locker,
	parks Parker,
) Holds {
	return &leasing{locks: locks, parks: parks}
}

func (h *leasing) Acquire(
	ctx context.Context,
	threadID string,
) (
	hold Hold,
	park context.Context,
	err error,
) {
	park, closePark := h.parks.Open(ctx, threadID)
	unlock, err := h.locks.Lock(park, threadID)
	if err != nil {
		closePark()
		return nil, nil, h.parks.Err(park, err)
	}
	return &holding{leasing: h, threadID: threadID, unlock: unlock, closePark: closePark}, park, nil
}

func (h *leasing) Preempt(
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
