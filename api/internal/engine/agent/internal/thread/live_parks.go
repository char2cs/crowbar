package thread

import (
	"context"
	"errors"
	"sync"
)

type LiveParks struct {
	mu       sync.Mutex
	byThread map[string]*liveThreadParks
}

var errPreempted = errors.New("thread: preempted by a stop")

func NewLiveParks() *LiveParks {
	return &LiveParks{byThread: map[string]*liveThreadParks{}}
}

func (p *LiveParks) Open(
	ctx context.Context,
	threadID string,
) (
	park context.Context,
	closePark func(),
) {
	park, cancel := context.WithCancelCause(ctx)
	p.mu.Lock()
	entry := p.entry(threadID)
	entry.cancels[&cancel] = struct{}{}
	stopped, waits := entry.stopped, entry.stopping > 0
	p.mu.Unlock()
	if waits {
		select {
		case <-stopped:
		case <-park.Done():
		}
	}
	return park, func() {
		cancel(nil)
		p.mu.Lock()
		defer p.mu.Unlock()
		delete(entry.cancels, &cancel)
		p.dropIfIdle(threadID, entry)
	}
}

func (p *LiveParks) Preempt(
	threadID string,
) (
	release func(),
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	entry := p.entry(threadID)
	if entry.stopping == 0 {
		entry.stopped = make(chan struct{})
	}
	entry.stopping++
	for cancel := range entry.cancels {
		(*cancel)(errPreempted)
	}
	return sync.OnceFunc(func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		entry.stopping--
		if entry.stopping == 0 {
			close(entry.stopped)
		}
		p.dropIfIdle(threadID, entry)
	})
}

func (p *LiveParks) Err(
	park context.Context,
	err error,
) error {
	if errors.Is(context.Cause(park), errPreempted) {
		return ErrStopped
	}
	return err
}

func (p *LiveParks) entry(
	threadID string,
) *liveThreadParks {
	entry, ok := p.byThread[threadID]
	if !ok {
		entry = &liveThreadParks{cancels: map[*context.CancelCauseFunc]struct{}{}}
		p.byThread[threadID] = entry
	}
	return entry
}

func (p *LiveParks) dropIfIdle(
	threadID string,
	entry *liveThreadParks,
) {
	if len(entry.cancels) == 0 && entry.stopping == 0 {
		delete(p.byThread, threadID)
	}
}
