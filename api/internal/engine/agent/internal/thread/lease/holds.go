package lease

import (
	"context"
	"fmt"
)

type Holds struct {
	locks *Locks
	parks *Parks
}

func NewHolds(
	locks *Locks,
	parks *Parks,
) *Holds {
	return &Holds{locks: locks, parks: parks}
}

func (h *Holds) Acquire(
	ctx context.Context,
	threadID string,
) (
	hold *Hold,
	park context.Context,
	err error,
) {
	park, closePark := h.parks.Open(ctx, threadID)
	unlock, err := h.locks.Lock(park, threadID)
	if err != nil {
		closePark()
		return nil, nil, h.parks.Err(park, err)
	}
	return &Hold{holds: h, threadID: threadID, unlock: unlock, closePark: closePark}, park, nil
}

func (h *Holds) Preempt(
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
