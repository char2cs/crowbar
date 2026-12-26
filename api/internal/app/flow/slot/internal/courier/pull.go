package courier

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (s *postal) Pull(
	ctx context.Context,
	query inquiry.Query,
) (
	contributions []collection.Contribution,
	err error,
) {
	mode, err := inquiry.ParseMode(query.Mode)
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
	results := make(chan collection.Settled, len(plan))
	budget := s.clock.After(footerBudget)
	detached := context.WithoutCancel(ctx)
	for index, item := range plan {
		s.calls.Add(1)
		go s.run(detached, index, item, results)
	}
	gathered := collection.NewGathering(plan)
	remaining, err := gathered.Collect(ctx, results, budget)
	if remaining > 0 {
		s.calls.Add(1)
		go s.announce(query.Space, results, remaining)
	}
	if err != nil {
		return nil, fmt.Errorf("slot: pull %s: %w", surfaceFooter, err)
	}
	return gathered.Answered(), nil
}

func (s *postal) Drain() {
	s.calls.Wait()
}

func (s *postal) announce(
	space string,
	results <-chan collection.Settled,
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
