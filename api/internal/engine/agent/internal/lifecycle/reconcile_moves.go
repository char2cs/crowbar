package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ReconcileMoves struct {
	store   port.Ledger
	applier MoveApplier
}

func NewReconcileMoves(
	store port.Ledger,
	applier MoveApplier,
) *ReconcileMoves {
	return &ReconcileMoves{store: store, applier: applier}
}

func (r *ReconcileMoves) Repair(
	ctx context.Context,
	threadID string,
) error {
	st, err := r.store.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile moves: thread %s: %w", threadID, err)
	}
	move, ok := st.PendingMove()
	if !ok || move.Phase != transcript.LedgerMoveApplying {
		return nil
	}
	if err = r.applier.ApplyMove(ctx, threadID, move.RequestID, move.Note); err != nil {
		return fmt.Errorf("lifecycle: boot reconcile moves: thread %s: %w", threadID, err)
	}
	return nil
}
