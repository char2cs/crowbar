package pool

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	poolmodel "github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	domaintrace "github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
	wasmmemory "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

func (p *instances) Call(
	ctx context.Context,
	demand Demand,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	return p.invoke(ctx, demand, poolmodel.Queue, export, args)
}

func (p *instances) Serve(
	ctx context.Context,
	demand Demand,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	return p.invoke(ctx, demand, poolmodel.Refuse, export, args)
}

func (p *instances) invoke(
	ctx context.Context,
	demand Demand,
	overflow poolmodel.Overflow,
	export string,
	args []any,
) (
	results []any,
	err error,
) {
	m, leave, err := p.acquireGated(ctx, demand, overflow)
	if err != nil {
		return nil, err
	}
	defer leave()
	return p.run(ctx, m, export, args)
}

func (p *instances) run(
	ctx context.Context,
	m *seat.Member,
	export string,
	args []any,
) (
	results []any,
	err error,
) {
	callCtx, done := p.cancels.Scope(ctx)
	defer done()
	results, err = m.Instance.Call(callCtx, export, args...)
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
	var failed fault.Failed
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
	var trap *crash.Error
	return errors.As(err, &trap) || errors.Is(err, budget.ErrCPUBudget)
}

func (p *instances) acquireGated(
	ctx context.Context,
	demand Demand,
	overflow poolmodel.Overflow,
) (
	m *seat.Member,
	leave func(),
	err error,
) {
	leave, err = p.gate.Enter(ctx)
	if err != nil {
		return nil, nil, err
	}
	m, err = p.acquire(ctx, demand, overflow)
	if err != nil {
		leave()
		return nil, nil, err
	}
	return m, leave, nil
}

func (p *instances) acquire(
	ctx context.Context,
	demand Demand,
	overflow poolmodel.Overflow,
) (
	m *seat.Member,
	err error,
) {
	if demand.Lane < Slot || int(demand.Lane) >= poolmodel.Count {
		return nil, unknownLane()
	}
	for {
		a, err := p.admit(demand, overflow)
		if err != nil {
			return nil, err
		}
		if a.Waiter != nil {
			a, err = p.await(ctx, demand.Lane, a)
		}
		if err != nil {
			return nil, err
		}
		if a.Member == nil {
			continue
		}
		if a.Member.Instance != nil {
			return a.Member, nil
		}
		return p.instantiate(ctx, a.Member)
	}
}

func (p *instances) Exclusive(
	ctx context.Context,
	run func(ctx context.Context) error,
) (
	err error,
) {
	if err = p.gate.Seal(ctx); err != nil {
		return err
	}
	defer p.gate.Open()
	return run(ctx)
}

func (p *instances) FailCall(
	_ context.Context,
	id domaintrace.ID,
	cause error,
) (
	err error,
) {
	if !p.cancels.Fail(id, cause) {
		return fault.NotFound{What: "call " + string(id)}
	}
	return nil
}

const openFailure = "pool: open instance: %w: %w"

func (p *instances) instantiate(
	ctx context.Context,
	m *seat.Member,
) (
	opened *seat.Member,
	err error,
) {
	opening, err := p.opener.Open(ctx)
	if err != nil {
		p.forget(m)
		gone := p.gone(ctx)
		if errors.Is(err, wasmmemory.ErrUnavailable) {
			return nil, errors.Join(memory(), gone)
		}
		return nil, errors.Join(fmt.Errorf(openFailure, instance.ErrStart, err), gone)
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, errors.Join(closed(), opening.Close(ctx), p.gone(ctx))
	}
	m.Instance = opening
	p.mu.Unlock()
	return m, nil
}

const joinFailure = "pool: background call: %w"

func (p *instances) Background(
	ctx context.Context,
	target string,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	j, queued := p.enqueue(target, export, args)
	if queued {
		return p.join(ctx, j)
	}
	m, leave, err := p.acquireGated(ctx, Demand{Lane: Background, Kind: export}, poolmodel.Queue)
	export, args = p.start(target, j)
	if err != nil {
		p.finish(j, nil, err)
		return nil, err
	}
	defer leave()
	results, err = p.run(ctx, m, export, args)
	p.finish(j, results, err)
	return results, err
}

func (p *instances) enqueue(
	target string,
	export string,
	args []any,
) (
	j *seat.Job,
	queued bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if j, queued = p.jobs[target]; queued {
		j.Export, j.Args = export, args
		return j, true
	}
	j = &seat.Job{Export: export, Args: args, Done: make(chan struct{})}
	p.jobs[target] = j
	return j, false
}

func (p *instances) start(
	target string,
	j *seat.Job,
) (
	export string,
	args []any,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.jobs, target)
	return j.Export, j.Args
}

func (p *instances) finish(
	j *seat.Job,
	results []any,
	err error,
) {
	j.Results, j.Err = results, err
	close(j.Done)
}

func (p *instances) join(
	ctx context.Context,
	j *seat.Job,
) (
	results []any,
	err error,
) {
	select {
	case <-j.Done:
		return j.Results, joined(j.Err)
	case <-ctx.Done():
		return nil, fmt.Errorf(joinFailure, ctx.Err())
	}
}

func joined(
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", instance.ErrJoined, err)
}

const deactivateExport = "deactivate"

func (p *instances) watch(
	ctx context.Context,
	m *seat.Member,
	stop <-chan struct{},
) {
	defer p.watchers.Done()
	for p.elapsed(stop) {
		if p.unload(ctx, m, stop) {
			return
		}
	}
}

func (p *instances) elapsed(
	stop <-chan struct{},
) (
	ok bool,
) {
	select {
	case <-stop:
		return false
	case <-p.clock.After(ceiling.IdleUnload):
		return true
	}
}

func (p *instances) unload(
	ctx context.Context,
	m *seat.Member,
	stop <-chan struct{},
) (
	done bool,
) {
	p.mu.Lock()
	select {
	case <-stop:
		p.mu.Unlock()
		return true
	default:
	}
	if m.Instance.Usage().Held {
		p.mu.Unlock()
		return false
	}
	m.Busy = true
	p.lanes[m.Lane].Remove(m)
	p.refill()
	p.mu.Unlock()
	if _, err := m.Instance.Call(ctx, deactivateExport); err != nil {
		p.reporter.Report(ctx, err)
	}
	p.dispose(ctx, m)
	return true
}
