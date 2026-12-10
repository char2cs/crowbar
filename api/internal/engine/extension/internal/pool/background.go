package pool

import (
	"context"
	"fmt"
)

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
