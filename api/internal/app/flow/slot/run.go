package slot

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func (s *Slot) run(
	ctx context.Context,
	index int,
	item planned,
	results chan<- settled,
) {
	defer s.calls.Done()
	items, err := s.caller.Slot(ctx, item.extension, surfaceFooter, item.call)
	results <- s.settle(ctx, index, item, items, err)
}

func (s *Slot) settle(
	ctx context.Context,
	index int,
	item planned,
	items []wit.SlotItem,
	err error,
) settled {
	answered := Contribution{Extension: item.extension, Status: failureStatus(err)}
	if err != nil {
		return settled{index: index, contribution: answered}
	}
	footer, found := firstFooter(items)
	if !found {
		return settled{index: index, contribution: answered, dropped: true}
	}
	answered.Status = StatusReady
	answered.Footer = footer
	return settled{index: index, contribution: answered, dropped: !s.valid(ctx, item, footer)}
}

func failureStatus(
	err error,
) Status {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, budget.ErrWallClock) {
		return StatusTimedOut
	}
	return StatusFailed
}

func firstFooter(
	items []wit.SlotItem,
) (
	footer wit.Footer,
	found bool,
) {
	for _, item := range items {
		if shown, isFooter := item.(wit.SlotItemFooter); isFooter {
			return shown.Value, true
		}
	}
	return footer, false
}
