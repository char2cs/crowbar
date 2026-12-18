package pool

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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
	gate     gate
	cancels  cancels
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

func (p *Pool) Stats() (stats Stats) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.lanes {
		stats = p.lanes[i].addTo(stats)
	}
	return stats
}

func (p *Pool) canOpen(
	lane Lane,
) (
	ok bool,
) {
	slot := len(p.lanes[Slot].members)
	user := len(p.lanes[User].members)
	background := len(p.lanes[Background].members)
	if slot+user+background >= model.MaxInstances {
		return false
	}
	shared := user+background < model.MaxUserAndBackground
	switch lane {
	case Slot:
		return slot < model.SlotLaneInstances
	case User:
		return shared
	case Background:
		return background < model.BackgroundLaneInstances && shared
	}
	return false
}

const (
	reasonBusy   = "busy"
	reasonMemory = "memory"
	reasonClosed = "closed"
	reasonLane   = "lane"
)

func busy() error { return model.Unavailable{Reason: reasonBusy} }

func memory() error { return model.Unavailable{Reason: reasonMemory} }

func closed() error { return model.Unavailable{Reason: reasonClosed} }

func unknownLane() error { return model.Invalid{Reason: reasonLane} }

type Stats struct {
	Instances int
	Memory    uint64
}

type Clock interface {
	After(d time.Duration) <-chan time.Time
}
