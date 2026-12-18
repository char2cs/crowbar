package pool

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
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
	var crash *runtime.CrashError
	return errors.As(err, &crash) || errors.Is(err, runtime.ErrCPUBudget)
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

func (p *Pool) Exclusive(
	ctx context.Context,
	run func(ctx context.Context) error,
) (
	err error,
) {
	if err = p.gate.seal(ctx); err != nil {
		return err
	}
	defer p.gate.open()
	return run(ctx)
}

func (p *Pool) FailCall(
	_ context.Context,
	trace domain.TraceID,
	reason string,
) (
	err error,
) {
	if !p.cancels.fail(trace, model.Failed{Reason: reason}) {
		return model.NotFound{What: "call " + string(trace)}
	}
	return nil
}

type traceKey struct{}

func WithTrace(
	ctx context.Context,
	trace domain.TraceID,
) (
	traced context.Context,
) {
	return context.WithValue(ctx, traceKey{}, trace)
}

func traceOf(
	ctx context.Context,
) (
	trace domain.TraceID,
	found bool,
) {
	trace, found = ctx.Value(traceKey{}).(domain.TraceID)
	return trace, found
}

const openFailure = "pool: open instance: %w"

func (p *Pool) instantiate(
	ctx context.Context,
	m *member,
) (
	opened *member,
	err error,
) {
	instance, err := p.opener.Open(ctx)
	if err != nil {
		p.forget(m)
		if errors.Is(err, runtime.ErrMemoryUnavailable) {
			return nil, memory()
		}
		return nil, fmt.Errorf(openFailure, err)
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, errors.Join(closed(), instance.Close(ctx))
	}
	m.instance = instance
	p.mu.Unlock()
	return m, nil
}

const joinFailure = "pool: background call: %w"

func (p *Pool) Background(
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
	m, leave, err := p.acquireGated(ctx, Background, Queue)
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

func (p *Pool) enqueue(
	target string,
	export string,
	args []any,
) (
	j *job,
	queued bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if j, queued = p.jobs[target]; queued {
		j.export, j.args = export, args
		return j, true
	}
	j = &job{export: export, args: args, done: make(chan struct{})}
	p.jobs[target] = j
	return j, false
}

func (p *Pool) start(
	target string,
	j *job,
) (
	export string,
	args []any,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.jobs, target)
	return j.export, j.args
}

func (p *Pool) finish(
	j *job,
	results []any,
	err error,
) {
	j.results, j.err = results, err
	close(j.done)
}

func (p *Pool) join(
	ctx context.Context,
	j *job,
) (
	results []any,
	err error,
) {
	select {
	case <-j.done:
		return j.results, j.err
	case <-ctx.Done():
		return nil, fmt.Errorf(joinFailure, ctx.Err())
	}
}

const deactivateExport = "deactivate"

func (p *Pool) watch(
	ctx context.Context,
	m *member,
	stop <-chan struct{},
) {
	defer p.watchers.Done()
	for p.elapsed(stop) {
		if p.unload(ctx, m, stop) {
			return
		}
	}
}

func (p *Pool) elapsed(
	stop <-chan struct{},
) (
	ok bool,
) {
	select {
	case <-stop:
		return false
	case <-p.clock.After(model.IdleUnload):
		return true
	}
}

func (p *Pool) unload(
	ctx context.Context,
	m *member,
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
	if m.instance.Usage().Held {
		p.mu.Unlock()
		return false
	}
	m.busy = true
	p.lanes[m.lane].remove(m)
	p.wake()
	p.mu.Unlock()
	if _, err := m.instance.Call(ctx, deactivateExport); err != nil {
		p.reporter.Report(ctx, err)
	}
	p.dispose(ctx, m)
	return true
}

type job struct {
	export  string
	args    []any
	done    chan struct{}
	results []any
	err     error
}
