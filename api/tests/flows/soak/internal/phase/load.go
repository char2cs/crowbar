package phase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/cycle"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

const (
	loadWorkers = 4
	loadPace    = time.Second
)

type Load struct {
	Flow    harness.Flow
	Cycles  []cycle.Cycle
	Workers int
	Every   time.Duration
}

func NewLoad(
	flow harness.Flow,
) Load {
	return Load{Flow: flow, Cycles: cycle.Mix(), Workers: loadWorkers, Every: loadPace}
}

func (l Load) Run(
	ctx context.Context,
) error {
	failures := make([]error, l.Workers)
	var workers sync.WaitGroup
	for worker := range l.Workers {
		workers.Go(func() { failures[worker] = l.work(ctx, worker) })
	}
	workers.Wait()
	return errors.Join(failures...)
}

func (l Load) work(
	ctx context.Context,
	worker int,
) (
	failure error,
) {
	ticks, stop := l.Flow.Clock.Ticker(l.Every)
	defer stop()
	for turn := worker; ctx.Err() == nil; turn++ {
		routine := l.Cycles[turn%len(l.Cycles)]
		if err := routine.Run(ctx, l.Flow); err != nil && ctx.Err() == nil {
			failure = errors.Join(failure, fmt.Errorf("worker %d: %s: %w", worker, routine.Name, err))
		}
		select {
		case <-ticks:
		case <-ctx.Done():
		}
	}
	return failure
}
