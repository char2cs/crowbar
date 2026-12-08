package pool

import (
	"context"
	"errors"
	"sync"
)

type Pool struct {
	opener   Opener
	clock    Clock
	reporter Reporter
	mu       sync.Mutex
	lanes    [laneCount]laneState
	jobs     map[string]*job
	closed   bool
	watchers sync.WaitGroup
}

func New(
	opener Opener,
	clock Clock,
	reporter Reporter,
) *Pool {
	return &Pool{opener: opener, clock: clock, reporter: reporter, jobs: map[string]*job{}}
}

func (p *Pool) Close(
	ctx context.Context,
) (
	err error,
) {
	idle := p.shutdown()
	p.watchers.Wait()
	for _, m := range idle {
		err = errors.Join(err, m.instance.Close(ctx))
	}
	return err
}

func (p *Pool) shutdown() (idle []*member) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	for i := range p.lanes {
		idle = append(idle, p.lanes[i].drain()...)
	}
	return idle
}
