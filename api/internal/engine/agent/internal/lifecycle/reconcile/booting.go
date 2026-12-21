package reconcile

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type booting struct {
	leftovers      func(ctx context.Context) error
	sweep          port.LedgerSweep
	runners        Settle
	repairMove     func(ctx context.Context, threadID string) error
	endCompactions func(ctx context.Context) error
}

func NewBoot(
	leftovers func(ctx context.Context) error,
	sweep port.LedgerSweep,
	runners Settle,
	repairMove func(ctx context.Context, threadID string) error,
	endCompactions func(ctx context.Context) error,
) Boot {
	return &booting{leftovers: leftovers, sweep: sweep, runners: runners, repairMove: repairMove, endCompactions: endCompactions}
}

func (b *booting) Run(
	ctx context.Context,
) error {
	threads, err := b.sweep.OpenChats(ctx)
	errs := []error{b.leftovers(ctx)}
	if err != nil {
		errs = append(errs, fmt.Errorf("lifecycle: booting reconcile: open threads: %w", err))
	}
	for _, threadID := range threads {
		errs = append(errs, b.runners.Settle(ctx, threadID), b.repairMove(ctx, threadID))
	}
	errs = append(errs, b.endCompactions(ctx))
	return errors.Join(errs...)
}
