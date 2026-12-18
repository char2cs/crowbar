package pool

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (p *Pool) admit(
	lane Lane,
	overflow Overflow,
) (
	a admission,
	err error,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return a, closed()
	}
	state := &p.lanes[lane]
	if m := state.idle(); m != nil {
		m.claim()
		return admission{member: m}, nil
	}
	openable := p.canOpen(lane)
	delay := openable && lane == User && len(state.members) > 0
	if openable && !delay {
		return admission{member: p.reserve(lane), fresh: true}, nil
	}
	if overflow == Refuse && !openable {
		return a, busy()
	}
	w := newWaiter()
	state.waiters = append(state.waiters, w)
	return admission{waiter: w, delay: delay}, nil
}

func (p *Pool) reserve(
	lane Lane,
) (
	m *member,
) {
	m = &member{lane: lane, busy: true}
	state := &p.lanes[lane]
	state.members = append(state.members, m)
	return m
}

const awaitFailure = "pool: await instance: %w"

func (p *Pool) await(
	ctx context.Context,
	lane Lane,
	a admission,
) (
	granted admission,
	err error,
) {
	if !a.delay {
		return p.awaitFree(ctx, lane, a.waiter)
	}
	granted, settled, err := p.awaitDelay(ctx, lane, a.waiter)
	if settled || err != nil {
		return granted, err
	}
	return p.awaitFree(ctx, lane, a.waiter)
}

func (p *Pool) awaitDelay(
	ctx context.Context,
	lane Lane,
	w *waiter,
) (
	granted admission,
	settled bool,
	err error,
) {
	select {
	case m := <-w.ready:
		return admission{member: m}, true, nil
	case <-p.clock.After(model.UserLaneWait):
		granted, settled = p.promote(lane, w)
		return granted, settled, nil
	case <-ctx.Done():
		p.abandon(ctx, lane, w)
		return admission{}, true, fmt.Errorf(awaitFailure, ctx.Err())
	}
}

func (p *Pool) awaitFree(
	ctx context.Context,
	lane Lane,
	w *waiter,
) (
	granted admission,
	err error,
) {
	select {
	case m := <-w.ready:
		return admission{member: m}, nil
	case <-ctx.Done():
		p.abandon(ctx, lane, w)
		return admission{}, fmt.Errorf(awaitFailure, ctx.Err())
	}
}

func (p *Pool) promote(
	lane Lane,
	w *waiter,
) (
	a admission,
	ok bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	state := &p.lanes[lane]
	if !p.canOpen(lane) || !state.dequeue(w) {
		return a, false
	}
	return admission{member: p.reserve(lane), fresh: true}, true
}

func (p *Pool) abandon(
	ctx context.Context,
	lane Lane,
	w *waiter,
) {
	p.mu.Lock()
	queued := p.lanes[lane].dequeue(w)
	p.mu.Unlock()
	if queued {
		return
	}
	if m := <-w.ready; m != nil {
		p.release(ctx, m)
	}
}

func (p *Pool) release(
	ctx context.Context,
	m *member,
) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		p.dispose(ctx, m)
		return
	}
	if w := p.lanes[m.lane].popWaiter(); w != nil {
		w.ready <- m
		p.mu.Unlock()
		return
	}
	m.busy = false
	m.parked = make(chan struct{})
	stop := m.parked
	p.watchers.Add(1)
	p.mu.Unlock()
	go p.watch(context.WithoutCancel(ctx), m, stop)
}

func (p *Pool) discard(
	ctx context.Context,
	m *member,
) {
	p.forget(m)
	p.dispose(ctx, m)
}

func (p *Pool) forget(
	m *member,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lanes[m.lane].remove(m)
	p.wake()
}

func (p *Pool) wake() {
	for i := range p.lanes {
		if w := p.lanes[i].popWaiter(); w != nil {
			w.ready <- nil
		}
	}
}

func (p *Pool) dispose(
	ctx context.Context,
	m *member,
) {
	if m.instance == nil {
		return
	}
	if err := m.instance.Close(ctx); err != nil {
		p.reporter.Report(ctx, err)
	}
}

type admission struct {
	member *member
	waiter *waiter
	fresh  bool
	delay  bool
}

type waiter struct {
	ready chan *member
}

func newWaiter() *waiter {
	return &waiter{ready: make(chan *member, 1)}
}
