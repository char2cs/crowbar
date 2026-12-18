package pool

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

func (p *Pool) Call(
	ctx context.Context,
	lane Lane,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	return p.invoke(ctx, lane, Queue, export, args)
}

func (p *Pool) Serve(
	ctx context.Context,
	lane Lane,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	return p.invoke(ctx, lane, Refuse, export, args)
}

func (p *Pool) invoke(
	ctx context.Context,
	lane Lane,
	overflow Overflow,
	export string,
	args []any,
) (
	results []any,
	err error,
) {
	m, leave, err := p.acquireGated(ctx, lane, overflow)
	if err != nil {
		return nil, err
	}
	defer leave()
	return p.run(ctx, m, export, args)
}

func (p *Pool) run(
	ctx context.Context,
	m *member,
	export string,
	args []any,
) (
	results []any,
	err error,
) {
	callCtx, done := p.cancels.scope(ctx)
	defer done()
	results, err = m.instance.Call(callCtx, export, args...)
	err = failedByTrace(callCtx, err)
	if crashed(err) {
		p.discard(ctx, m)
		return results, err
	}
	p.release(ctx, m)
	return results, err
}

func failedByTrace(
	ctx context.Context,
	err error,
) (
	failure error,
) {
	if err == nil {
		return nil
	}
	var failed model.Failed
	if cause := context.Cause(ctx); errors.As(cause, &failed) {
		return errors.Join(err, cause)
	}
	return err
}

func crashed(
	err error,
) (
	ok bool,
) {
	var crash *crash.Error
	return errors.As(err, &crash) || errors.Is(err, budget.ErrCPUBudget)
}

func (p *Pool) acquireGated(
	ctx context.Context,
	lane Lane,
	overflow Overflow,
) (
	m *member,
	leave func(),
	err error,
) {
	leave, err = p.gate.enter(ctx)
	if err != nil {
		return nil, nil, err
	}
	m, err = p.acquire(ctx, lane, overflow)
	if err != nil {
		leave()
		return nil, nil, err
	}
	return m, leave, nil
}

func (p *Pool) acquire(
	ctx context.Context,
	lane Lane,
	overflow Overflow,
) (
	m *member,
	err error,
) {
	if lane < Slot || int(lane) >= laneCount {
		return nil, unknownLane()
	}
	for {
		a, err := p.admit(lane, overflow)
		if err != nil {
			return nil, err
		}
		if a.waiter != nil {
			a, err = p.await(ctx, lane, a)
		}
		if err != nil {
			return nil, err
		}
		if a.member == nil {
			continue
		}
		if !a.fresh {
			return a.member, nil
		}
		return p.instantiate(ctx, a.member)
	}
}
