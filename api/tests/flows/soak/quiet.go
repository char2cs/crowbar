package soak

import (
	"context"
	"fmt"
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
	return settled(ctx, probe)
}

func settled(
	ctx context.Context,
	probe Probe,
) (
	Sample,
	error,
) {
	floor, err := probe.Sample(ctx)
	if err != nil {
		return Sample{}, fmt.Errorf("settle: %w", err)
	}
	for {
		next, nextErr := probe.Sample(ctx)
		if nextErr != nil {
			return Sample{}, fmt.Errorf("settle: %w", nextErr)
		}
		if next.Goroutines >= floor.Goroutines {
			return floor, nil
		}
		floor = next
	}
}
