package process

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type processSlots struct {
	mu       sync.Mutex
	perOwner int
	total    int
	running  map[domain.ExtensionID]int
	inUse    int
	queue    []*processWaiter
}

func newSlots(
	perOwner int,
	total int,
) (
	pool *processSlots,
) {
	return &processSlots{
		perOwner: perOwner,
		total:    total,
		running:  make(map[domain.ExtensionID]int),
	}
}

func laneOf(
	origin domain.Origin,
) (
	lane processLane,
) {
	if origin.Kind() == domain.OriginKindUser || origin.Kind() == domain.OriginKindAgent {
		return laneForeground
	}
	return laneBackground
}

func (s *processSlots) acquire(
	ctx context.Context,
	owner domain.ExtensionID,
	lane processLane,
) (
	err error,
) {
	entry := &processWaiter{owner: owner, lane: lane, granted: make(chan struct{})}
	s.mu.Lock()
	s.queue = append(s.queue, entry)
	s.dispatch()
	s.mu.Unlock()
	select {
	case <-entry.granted:
		return nil
	case <-ctx.Done():
		return s.abandon(entry, ctx.Err())
	}
}

func (s *processSlots) abandon(
	entry *processWaiter,
	cause error,
) (
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.admitted {
		s.free(entry.owner)
	}
	s.queue = slices.DeleteFunc(s.queue, func(queued *processWaiter) bool { return queued == entry })
	return fmt.Errorf("process: wait for a slot: %w: %w", fault.ErrCancelled, cause)
}

func (s *processSlots) release(
	owner domain.ExtensionID,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.free(owner)
}

func (s *processSlots) free(
	owner domain.ExtensionID,
) {
	s.running[owner]--
	s.inUse--
	s.dispatch()
}

func (s *processSlots) dispatch() {
	for _, lane := range []processLane{laneForeground, laneBackground} {
		if s.admitFirst(lane) {
			s.dispatch()
			return
		}
	}
}

func (s *processSlots) admitFirst(
	lane processLane,
) (
	admitted bool,
) {
	if s.inUse >= s.total {
		return false
	}
	index := slices.IndexFunc(s.queue, func(entry *processWaiter) bool {
		return entry.lane == lane && s.running[entry.owner] < s.perOwner
	})
	if index < 0 {
		return false
	}
	entry := s.queue[index]
	s.queue = slices.Delete(s.queue, index, index+1)
	s.running[entry.owner]++
	s.inUse++
	entry.admitted = true
	close(entry.granted)
	return true
}
