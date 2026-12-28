package pool

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	poolmodel "github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"
)

type instances struct {
	opener   instance.Opener
	clock    clock.Sleeper
	reporter report.Sink
	mu       sync.Mutex
	lanes    [poolmodel.Count]seat.State
	jobs     map[string]*seat.Job
	closed   bool
	watchers sync.WaitGroup
	gate     seat.Gate
	cancels  trace.Cancels
	live     int
}

func (p *instances) Close(
	ctx context.Context,
) (
	err error,
) {
	idle := p.shutdown()
	p.watchers.Wait()
	for _, m := range idle {
		err = errors.Join(err, m.Instance.Close(ctx), p.gone(ctx))
	}
	return errors.Join(err, p.retire(ctx))
}

func (p *instances) gone(
	ctx context.Context,
) error {
	p.mu.Lock()
	p.live--
	p.mu.Unlock()
	return p.retire(ctx)
}

func (p *instances) retire(
	ctx context.Context,
) error {
	spent := p.spent()
	if spent == nil {
		return nil
	}
	return spent.Close(ctx)
}

func (p *instances) spent() instance.Opener {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closed || p.live > 0 {
		return nil
	}
	spent := p.opener
	p.opener = nil
	return spent
}

func (p *instances) shutdown() (idle []*seat.Member) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	for i := range p.lanes {
		idle = append(idle, p.lanes[i].Drain()...)
	}
	return idle
}

func (p *instances) Stats() (stats Stats) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.lanes {
		stats = p.lanes[i].AddTo(stats)
	}
	return stats
}

func (p *instances) canOpen(
	lane Lane,
) (
	ok bool,
) {
	slot := len(p.lanes[Slot].Members)
	user := len(p.lanes[User].Members)
	background := len(p.lanes[Background].Members)
	if slot+user+background >= ceiling.MaxInstances {
		return false
	}
	shared := user+background < ceiling.MaxUserAndBackground
	switch lane {
	case Slot:
		return slot < ceiling.SlotLaneInstances
	case User:
		return shared
	case Background:
		return background < ceiling.BackgroundLaneInstances && shared
	}
	return false
}

const (
	reasonBusy   = "busy"
	reasonMemory = "memory"
	reasonClosed = "closed"
	reasonLane   = "lane"
)

func busy() error { return fault.Unavailable{Reason: reasonBusy} }

func memory() error { return fault.Unavailable{Reason: reasonMemory} }

func closed() error { return fault.Unavailable{Reason: reasonClosed} }

func unknownLane() error { return fault.Invalid{Reason: reasonLane} }

func (p *instances) admit(
	demand Demand,
	overflow poolmodel.Overflow,
) (
	a seat.Admission,
	err error,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return a, closed()
	}
	state := &p.lanes[demand.Lane]
	full := state.Full(demand.Kind)
	if m := state.Idle(); m != nil && !full {
		m.Grant(demand.Kind)
		return seat.Admission{Member: m}, nil
	}
	openable := !full && p.canOpen(demand.Lane)
	delay := openable && p.shares(demand.Lane)
	if openable && !delay {
		return seat.Admission{Member: p.reserve(demand)}, nil
	}
	if overflow == poolmodel.Refuse && !openable {
		return a, busy()
	}
	w := seat.NewWaiter(demand.Kind)
	state.Waiters = append(state.Waiters, w)
	return seat.Admission{Waiter: w, Delay: delay}, nil
}

func (p *instances) shares(
	lane Lane,
) bool {
	return lane == User && len(p.lanes[lane].Members) > 0
}

func (p *instances) reserve(
	demand Demand,
) (
	m *seat.Member,
) {
	m = &seat.Member{Lane: demand.Lane, Kind: demand.Kind, Busy: true}
	state := &p.lanes[demand.Lane]
	state.Members = append(state.Members, m)
	p.live++
	return m
}

const awaitFailure = "pool: await instance: %w"

func (p *instances) await(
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

func (p *instances) awaitDelay(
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
	case <-p.clock.After(ceiling.UserLaneWait):
		granted, settled = p.promote(lane, w)
		return granted, settled, nil
	case <-ctx.Done():
		p.abandon(ctx, lane, w)
		return seat.Admission{}, true, fmt.Errorf(awaitFailure, ctx.Err())
	}
}

func (p *instances) awaitFree(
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

func (p *instances) promote(
	lane Lane,
	w *seat.Waiter,
) (
	a seat.Admission,
	ok bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	state := &p.lanes[lane]
	openable := p.canOpen(lane) && !state.Full(w.Kind)
	if !openable || !state.Dequeue(w) {
		return a, false
	}
	return seat.Admission{Member: p.reserve(Demand{Lane: lane, Kind: w.Kind})}, true
}

func (p *instances) abandon(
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
	p.giveBack(ctx, <-w.Ready)
}

func (p *instances) giveBack(
	ctx context.Context,
	m *seat.Member,
) {
	if m == nil {
		return
	}
	if m.Instance == nil {
		p.vacate(ctx, m)
		return
	}
	p.release(ctx, m)
}

func (p *instances) vacate(
	ctx context.Context,
	m *seat.Member,
) {
	p.forget(m)
	if err := p.gone(ctx); err != nil {
		p.reporter.Report(ctx, err)
	}
}

func (p *instances) release(
	ctx context.Context,
	m *seat.Member,
) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		p.dispose(ctx, m)
		return
	}
	m.Busy = false
	if w := p.lanes[m.Lane].PopWaiter(); w != nil {
		m.Grant(w.Kind)
		w.Ready <- m
		p.mu.Unlock()
		return
	}
	m.Parked = make(chan struct{})
	stop := m.Parked
	p.watchers.Add(1)
	p.mu.Unlock()
	go p.watch(context.WithoutCancel(ctx), m, stop)
}

func (p *instances) discard(
	ctx context.Context,
	m *seat.Member,
) {
	p.forget(m)
	p.dispose(ctx, m)
}

func (p *instances) forget(
	m *seat.Member,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lanes[m.Lane].Remove(m)
	p.refill()
}

func (p *instances) refill() {
	for i := range p.lanes {
		p.handPlace(Lane(i))
	}
}

func (p *instances) handPlace(
	lane Lane,
) {
	if !p.canOpen(lane) {
		return
	}
	if w := p.lanes[lane].PopWaiter(); w != nil {
		w.Ready <- p.reserve(Demand{Lane: lane, Kind: w.Kind})
	}
}

func (p *instances) dispose(
	ctx context.Context,
	m *seat.Member,
) {
	if m.Instance == nil {
		return
	}
	if err := errors.Join(m.Instance.Close(ctx), p.gone(ctx)); err != nil {
		p.reporter.Report(ctx, err)
	}
}
