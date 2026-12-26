package slot

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type quota struct {
	mu       sync.Mutex
	perOwner int
	total    int
	running  map[extension.ID]int
	inUse    int
	queue    []*waiter
}

func (s *quota) Acquire(
	ctx context.Context,
	owner extension.ID,
	lane Lane,
) (
	err error,
) {
	entry := &waiter{owner: owner, lane: lane, granted: make(chan struct{})}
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

func (s *quota) abandon(
	entry *waiter,
	cause error,
) (
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.admitted {
		s.free(entry.owner)
	}
	s.queue = slices.DeleteFunc(s.queue, func(queued *waiter) bool { return queued == entry })
	return fmt.Errorf("process: wait for a slot: %w: %w", fault.ErrCancelled, cause)
}

func (s *quota) Release(
	owner extension.ID,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.free(owner)
}

func (s *quota) free(
	owner extension.ID,
) {
	s.running[owner]--
	s.inUse--
	s.dispatch()
}

func (s *quota) dispatch() {
	for _, lane := range []Lane{Foreground, Background} {
		if s.admitFirst(lane) {
			s.dispatch()
			return
		}
	}
}

func (s *quota) admitFirst(
	lane Lane,
) (
	admitted bool,
) {
	if s.inUse >= s.total {
		return false
	}
	index := slices.IndexFunc(s.queue, func(entry *waiter) bool {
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

func NewTable(
	perOwner int,
	total int,
) (
	table Table,
) {
	return &quota{
		perOwner: perOwner,
		total:    total,
		running:  make(map[extension.ID]int),
	}
}
