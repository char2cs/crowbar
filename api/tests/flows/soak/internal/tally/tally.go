package tally

import (
	"context"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/cycle"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

type Tally struct {
	guard  sync.Mutex
	counts []Count
}

func (t *Tally) Wrap(
	cycles []cycle.Cycle,
) (
	wrapped []cycle.Cycle,
) {
	t.guard.Lock()
	defer t.guard.Unlock()
	for _, entry := range cycles {
		wrapped = append(wrapped, cycle.Cycle{Name: entry.Name, Run: t.cycle(len(t.counts), entry.Run)})
		t.counts = append(t.counts, Count{Name: entry.Name})
	}
	return wrapped
}

func (t *Tally) cycle(
	index int,
	run func(ctx context.Context, flow harness.Flow) error,
) func(ctx context.Context, flow harness.Flow) error {
	return func(
		ctx context.Context,
		flow harness.Flow,
	) error {
		err := run(ctx, flow)
		if err == nil {
			t.addDone(index)
			return nil
		}
		if ctx.Err() == nil {
			t.addFailed(index)
		}
		return err
	}
}

func (t *Tally) addDone(
	index int,
) {
	t.guard.Lock()
	defer t.guard.Unlock()
	t.counts[index].Done++
}

func (t *Tally) addFailed(
	index int,
) {
	t.guard.Lock()
	defer t.guard.Unlock()
	t.counts[index].Failed++
}

func (t *Tally) Counts() []Count {
	t.guard.Lock()
	defer t.guard.Unlock()
	return slices.Clone(t.counts)
}

func (t *Tally) WriteReport(
	w io.Writer,
	duration time.Duration,
	pace time.Duration,
) error {
	if _, err := fmt.Fprintf(w, "soak: duration %s, pace %s\n", duration, pace); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	for _, count := range t.Counts() {
		if _, err := fmt.Fprintf(w, "soak: %s done %d, failed %d\n", count.Name, count.Done, count.Failed); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	return nil
}
