package soak

import (
	"context"
	"sync"
)

type Quiet struct {
	gate sync.RWMutex
}

func (q *Quiet) Wrap(
	cycles []Cycle,
) (
	wrapped []Cycle,
) {
	for _, cycle := range cycles {
		wrapped = append(wrapped, Cycle{Name: cycle.Name, Run: q.cycle(cycle.Run)})
	}
	return wrapped
}

func (q *Quiet) cycle(
	run func(ctx context.Context, flow Flow) error,
) func(ctx context.Context, flow Flow) error {
	return func(
		ctx context.Context,
		flow Flow,
	) error {
		q.gate.RLock()
		defer q.gate.RUnlock()
		return run(ctx, flow)
	}
}

func (q *Quiet) Sample(
	ctx context.Context,
	probe Probe,
) (
	Sample,
	error,
) {
	q.gate.Lock()
	defer q.gate.Unlock()
	return probe.Sample(ctx)
}
