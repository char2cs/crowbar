package collection

import (
	"context"
	"time"
)

type Gathering struct {
	contributions []Contribution
	dropped       []bool
}

func NewGathering(
	plan []Planned,
) *Gathering {
	pending := make([]Contribution, len(plan))
	for index, item := range plan {
		pending[index] = Contribution{Extension: item.Extension, Status: StatusPending}
	}
	return &Gathering{contributions: pending, dropped: make([]bool, len(plan))}
}

func (g *Gathering) Collect(
	ctx context.Context,
	results <-chan Settled,
	budget <-chan time.Time,
) (
	remaining int,
	err error,
) {
	remaining = len(g.contributions)
	for remaining > 0 {
		select {
		case one := <-results:
			g.contributions[one.Index] = one.Contribution
			g.dropped[one.Index] = one.Dropped
			remaining--
		case <-budget:
			return remaining, nil
		case <-ctx.Done():
			return remaining, ctx.Err()
		}
	}
	return 0, nil
}

func (g *Gathering) Answered() (
	kept []Contribution,
) {
	kept = make([]Contribution, 0, len(g.contributions))
	for index, contribution := range g.contributions {
		if !g.dropped[index] {
			kept = append(kept, contribution)
		}
	}
	return kept
}
