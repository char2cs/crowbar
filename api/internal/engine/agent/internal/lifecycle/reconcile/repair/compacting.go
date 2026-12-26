package repair

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type compacting struct {
	sweep ledger.Sweep
	store ledger.Ledger
}

func NewCompactions(
	sweep ledger.Sweep,
	store ledger.Ledger,
) Compactions {
	return &compacting{sweep: sweep, store: store}
}

func (r *compacting) End(
	ctx context.Context,
) error {
	threads, err := r.sweep.CompactingChats(ctx)
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile compactions: %w", err)
	}
	var errs []error
	for _, threadID := range threads {
		if _, _, err := r.store.Do(ctx, threadID, prompt.EndCompaction); err != nil {
			errs = append(errs, fmt.Errorf("lifecycle: boot reconcile compactions: %s: %w", threadID, err))
		}
	}
	return errors.Join(errs...)
}
