package lifecycle

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ReconcileBoot struct {
	sweep       port.LedgerSweep
	runners     *ReconcileRunner
	moves       *ReconcileMoves
	compactions *ReconcileCompactions
}

func NewReconcileBoot(
	sweep port.LedgerSweep,
	runners *ReconcileRunner,
	moves *ReconcileMoves,
	compactions *ReconcileCompactions,
) *ReconcileBoot {
	return &ReconcileBoot{sweep: sweep, runners: runners, moves: moves, compactions: compactions}
}

func (b *ReconcileBoot) Run(
	ctx context.Context,
) error {
	threads, err := b.sweep.OpenChats(ctx)
	var errs []error
	if err != nil {
		errs = append(errs, fmt.Errorf("lifecycle: boot reconcile: open threads: %w", err))
	}
	for _, threadID := range threads {
		errs = append(errs, b.runners.Settle(ctx, threadID), b.moves.Repair(ctx, threadID))
	}
	errs = append(errs, b.compactions.End(ctx))
	return errors.Join(errs...)
}
