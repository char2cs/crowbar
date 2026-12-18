package quiet

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/cycle"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
)

type Quiet struct {
	gate sync.RWMutex
}

func (q *Quiet) Wrap(
	cycles []cycle.Cycle,
) (
	wrapped []cycle.Cycle,
) {
	for _, entry := range cycles {
		wrapped = append(wrapped, cycle.Cycle{Name: entry.Name, Run: q.cycle(entry.Run)})
	}
	return wrapped
}

func (q *Quiet) cycle(
	run func(ctx context.Context, flow harness.Flow) error,
) func(ctx context.Context, flow harness.Flow) error {
	return func(
		ctx context.Context,
		flow harness.Flow,
	) error {
		q.gate.RLock()
		defer q.gate.RUnlock()
		return run(ctx, flow)
	}
}

func (q *Quiet) Sample(
	ctx context.Context,
	probe sampler.Probe,
) (
	sampler.Sample,
	error,
) {
	q.gate.Lock()
	defer q.gate.Unlock()
	return probe.Sample(ctx)
}
