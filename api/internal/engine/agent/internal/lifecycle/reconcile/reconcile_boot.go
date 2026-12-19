package reconcile

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Boot interface {
	Run(
		ctx context.Context,
	) error
}

type boot struct {
	leftovers   Leftovers
	sweep       port.LedgerSweep
	runners     Runner
	moves       Moves
	compactions Compactions
}

func NewBoot(
	leftovers Leftovers,
	sweep port.LedgerSweep,
	runners Runner,
	moves Moves,
	compactions Compactions,
) Boot {
	return &boot{leftovers: leftovers, sweep: sweep, runners: runners, moves: moves, compactions: compactions}
}

func (b *boot) Run(
	ctx context.Context,
) error {
	threads, err := b.sweep.OpenChats(ctx)
	errs := []error{b.leftovers.Sweep(ctx)}
	if err != nil {
		errs = append(errs, fmt.Errorf("lifecycle: boot reconcile: open threads: %w", err))
	}
	for _, threadID := range threads {
		errs = append(errs, b.runners.Settle(ctx, threadID), b.moves.Repair(ctx, threadID))
	}
	errs = append(errs, b.compactions.End(ctx))
	return errors.Join(errs...)
}
