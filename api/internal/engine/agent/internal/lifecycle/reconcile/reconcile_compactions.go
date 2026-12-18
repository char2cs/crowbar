package reconcile

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Compactions struct {
	sweep port.LedgerSweep
	Store port.Ledger
}

func NewCompactions(
	sweep port.LedgerSweep,
	store port.Ledger,
) *Compactions {
	return &Compactions{sweep: sweep, Store: store}
}

func (r *Compactions) End(
	ctx context.Context,
) error {
	threads, err := r.sweep.CompactingChats(ctx)
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile compactions: %w", err)
	}
	var errs []error
	for _, threadID := range threads {
		if _, _, err := r.Store.Do(ctx, threadID, ledger.EndCompaction); err != nil {
			errs = append(errs, fmt.Errorf("lifecycle: boot reconcile compactions: %s: %w", threadID, err))
		}
	}
	return errors.Join(errs...)
}
