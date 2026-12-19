package pool

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/exclusive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"
)

type Pool struct {
	opener   instance.Opener
	clock    clock.Sleeper
	reporter report.Reporter
	mu       sync.Mutex
	lanes    [seat.Count]seat.State
	jobs     map[string]*job
	closed   bool
	watchers sync.WaitGroup
	gate     exclusive.Gate
	cancels  trace.Cancels
}

func New(
	opener instance.Opener,
	clock clock.Sleeper,
	reporter report.Reporter,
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
		err = errors.Join(err, m.Instance.Close(ctx))
	}
	return err
}

func (p *Pool) shutdown() (idle []*seat.Member) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	for i := range p.lanes {
		idle = append(idle, p.lanes[i].Drain()...)
	}
	return idle
}

func (p *Pool) Stats() (stats Stats) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.lanes {
		stats = p.lanes[i].AddTo(stats)
	}
	return stats
}

func (p *Pool) canOpen(
	lane Lane,
) (
	ok bool,
) {
	slot := len(p.lanes[Slot].Members)
	user := len(p.lanes[User].Members)
	background := len(p.lanes[Background].Members)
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

func (p *Pool) admit(
	lane Lane,
	overflow Overflow,
) (
	a seat.Admission,
	err error,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return a, closed()
	}
	state := &p.lanes[lane]
	if m := state.Idle(); m != nil {
		m.Claim()
		return seat.Admission{Member: m}, nil
	}
	openable := p.canOpen(lane)
	delay := openable && lane == User && len(state.Members) > 0
	if openable && !delay {
		return seat.Admission{Member: p.reserve(lane), Fresh: true}, nil
	}
	if overflow == Refuse && !openable {
		return a, busy()
	}
	w := seat.NewWaiter()
	state.Waiters = append(state.Waiters, w)
	return seat.Admission{Waiter: w, Delay: delay}, nil
}

func (p *Pool) reserve(
	lane Lane,
) (
	m *seat.Member,
) {
	m = &seat.Member{Lane: lane, Busy: true}
	state := &p.lanes[lane]
	state.Members = append(state.Members, m)
	return m
}

const awaitFailure = "pool: await instance: %w"

func (p *Pool) await(
	ctx context.Context,
	lane Lane,
	a seat.Admission,
) (
	granted seat.Admission,
	err error,
) {
	if !a.Delay {
		return p.awaitFree(ctx, lane, a.Waiter)
	}
	granted, settled, err := p.awaitDelay(ctx, lane, a.Waiter)
	if settled || err != nil {
		return granted, err
	}
	return p.awaitFree(ctx, lane, a.Waiter)
}

func (p *Pool) awaitDelay(
	ctx context.Context,
	lane Lane,
	w *seat.Waiter,
) (
	granted seat.Admission,
	settled bool,
	err error,
) {
	select {
	case m := <-w.Ready:
		return seat.Admission{Member: m}, true, nil
	case <-p.clock.After(model.UserLaneWait):
		granted, settled = p.promote(lane, w)
		return granted, settled, nil
	case <-ctx.Done():
		p.abandon(ctx, lane, w)
		return seat.Admission{}, true, fmt.Errorf(awaitFailure, ctx.Err())
	}
}

func (p *Pool) awaitFree(
	ctx context.Context,
	lane Lane,
	w *seat.Waiter,
) (
	granted seat.Admission,
	err error,
) {
	select {
	case m := <-w.Ready:
		return seat.Admission{Member: m}, nil
	case <-ctx.Done():
		p.abandon(ctx, lane, w)
		return seat.Admission{}, fmt.Errorf(awaitFailure, ctx.Err())
	}
}

func (p *Pool) promote(
	lane Lane,
	w *seat.Waiter,
) (
	a seat.Admission,
	ok bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	state := &p.lanes[lane]
	if !p.canOpen(lane) || !state.Dequeue(w) {
		return a, false
	}
	return seat.Admission{Member: p.reserve(lane), Fresh: true}, true
}

func (p *Pool) abandon(
	ctx context.Context,
	lane Lane,
	w *seat.Waiter,
) {
	p.mu.Lock()
	queued := p.lanes[lane].Dequeue(w)
	p.mu.Unlock()
	if queued {
		return
	}
	if m := <-w.Ready; m != nil {
		p.release(ctx, m)
	}
}

func (p *Pool) release(
	ctx context.Context,
	m *seat.Member,
) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		p.dispose(ctx, m)
		return
	}
	if w := p.lanes[m.Lane].PopWaiter(); w != nil {
		w.Ready <- m
		p.mu.Unlock()
		return
	}
	m.Busy = false
	m.Parked = make(chan struct{})
	stop := m.Parked
	p.watchers.Add(1)
	p.mu.Unlock()
	go p.watch(context.WithoutCancel(ctx), m, stop)
}

func (p *Pool) discard(
	ctx context.Context,
	m *seat.Member,
) {
	p.forget(m)
	p.dispose(ctx, m)
}

func (p *Pool) forget(
	m *seat.Member,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lanes[m.Lane].Remove(m)
	p.wake()
}

func (p *Pool) wake() {
	for i := range p.lanes {
		if w := p.lanes[i].PopWaiter(); w != nil {
			w.Ready <- nil
		}
	}
}

func (p *Pool) dispose(
	ctx context.Context,
	m *seat.Member,
) {
	if m.Instance == nil {
		return
	}
	if err := m.Instance.Close(ctx); err != nil {
		p.reporter.Report(ctx, err)
	}
}
