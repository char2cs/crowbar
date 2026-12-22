package courier

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func (s *postal) run(
	ctx context.Context,
	index int,
	item collection.Planned,
	results chan<- collection.Settled,
) {
	defer s.calls.Done()
	items, err := s.caller.Slot(ctx, item.Extension, surfaceFooter, item.Call)
	results <- s.settle(ctx, index, item, items, err)
}

func (s *postal) settle(
	ctx context.Context,
	index int,
	item collection.Planned,
	items []wittypes.SlotItem,
	err error,
) collection.Settled {
	answered := collection.Contribution{Extension: item.Extension, Status: failureStatus(err)}
	if err != nil {
		return collection.Settled{Index: index, Contribution: answered}
	}
	footer, found := firstFooter(items)
	if !found {
		return collection.Settled{Index: index, Contribution: answered, Dropped: true}
	}
	answered.Status = collection.StatusReady
	answered.Footer = footer
	return collection.Settled{Index: index, Contribution: answered, Dropped: !s.valid(ctx, item, footer)}
}

func failureStatus(
	err error,
) collection.Status {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, budget.ErrWallClock) {
		return collection.StatusTimedOut
	}
	return collection.StatusFailed
}

func firstFooter(
	items []wittypes.SlotItem,
) (
	footer wittypes.Footer,
	found bool,
) {
	for _, item := range items {
		if shown, isFooter := item.(wittypes.SlotItemFooter); isFooter {
			return shown.Value, true
		}
	}
	return footer, false
}
