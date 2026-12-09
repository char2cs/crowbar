package lifecycle

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ReconcileCompactions struct {
	sweep port.LedgerSweep
	store port.Ledger
}

func NewReconcileCompactions(
	sweep port.LedgerSweep,
	store port.Ledger,
) *ReconcileCompactions {
	return &ReconcileCompactions{sweep: sweep, store: store}
}

func (r *ReconcileCompactions) End(
	ctx context.Context,
) error {
	threads, err := r.sweep.CompactingChats(ctx)
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile compactions: %w", err)
	}
	var errs []error
	for _, threadID := range threads {
		if _, _, err := r.store.Do(ctx, threadID, transcript.LedgerEndCompaction); err != nil {
			errs = append(errs, fmt.Errorf("lifecycle: boot reconcile compactions: %s: %w", threadID, err))
		}
	}
	return errors.Join(errs...)
}
