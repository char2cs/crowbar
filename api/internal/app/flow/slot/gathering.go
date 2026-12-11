package slot

import (
	"context"
	"time"
)

type gathering struct {
	contributions []Contribution
	dropped       []bool
}

func newGathering(
	plan []planned,
) *gathering {
	pending := make([]Contribution, len(plan))
	for index, item := range plan {
		pending[index] = Contribution{Extension: item.extension, Status: StatusPending}
	}
	return &gathering{contributions: pending, dropped: make([]bool, len(plan))}
}

func (g *gathering) collect(
	ctx context.Context,
	results <-chan settled,
	budget <-chan time.Time,
) (
	remaining int,
	err error,
) {
	remaining = len(g.contributions)
	for remaining > 0 {
		select {
		case one := <-results:
			g.contributions[one.index] = one.contribution
			g.dropped[one.index] = one.dropped
			remaining--
		case <-budget:
			return remaining, nil
		case <-ctx.Done():
			return remaining, ctx.Err()
		}
	}
	return 0, nil
}

func (g *gathering) answered() (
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
