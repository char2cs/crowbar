package slot

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (s *Slot) Pull(
	ctx context.Context,
	query Query,
) (
	contributions []Contribution,
	err error,
) {
	mode, err := parseMode(query.Mode)
	if err != nil {
		return nil, err
	}
	plan, err := s.plan(ctx, query, mode)
	if err != nil {
		return nil, err
	}
	if len(plan) == 0 {
		return nil, nil
	}
	results := make(chan settled, len(plan))
	budget := s.clock.After(footerBudget)
	detached := context.WithoutCancel(ctx)
	for index, item := range plan {
		s.calls.Add(1)
		go s.run(detached, index, item, results)
	}
	gathered := newGathering(plan)
	remaining, err := gathered.collect(ctx, results, budget)
	if remaining > 0 {
		s.calls.Add(1)
		go s.announce(query.Space, results, remaining)
	}
	if err != nil {
		return nil, fmt.Errorf("slot: pull %s: %w", surfaceFooter, err)
	}
	return gathered.answered(), nil
}

func (s *Slot) Drain() {
	s.calls.Wait()
}

func (s *Slot) announce(
	space string,
	results <-chan settled,
	remaining int,
) {
	defer s.calls.Done()
	for range remaining {
		<-results
		s.signals.Signal(event.Signal{
			Name:     event.SlotChanged,
			Target:   space,
			Revision: s.revisions.Advance(space),
		})
	}
}
