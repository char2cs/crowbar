package exclusion

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type parking struct {
	mu       sync.Mutex
	byThread map[string]*threadParks
}

var errPreempted = errors.New("thread: preempted by a stop")

func NewParks() Parks {
	return &parking{byThread: map[string]*threadParks{}}
}

func (p *parking) Open(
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

func (p *parking) Preempt(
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

func (p *parking) Err(
	park context.Context,
	err error,
) error {
	if errors.Is(context.Cause(park), errPreempted) {
		return record.ErrStopped
	}
	return err
}

func (p *parking) entry(
	threadID string,
) *threadParks {
	entry, ok := p.byThread[threadID]
	if !ok {
		entry = &threadParks{cancels: map[*context.CancelCauseFunc]struct{}{}}
		p.byThread[threadID] = entry
	}
	return entry
}

func (p *parking) dropIfIdle(
	threadID string,
	entry *threadParks,
) {
	if len(entry.cancels) == 0 && entry.stopping == 0 {
		delete(p.byThread, threadID)
	}
}
