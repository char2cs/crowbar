package pool

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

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
	case <-p.clock.After(ceiling.UserLaneWait):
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
