package reconcile

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Moves interface {
	Repair(
		ctx context.Context,
		threadID string,
	) error
}

type moves struct {
	store   port.Ledger
	applier move.Applier
}

func NewMoves(
	store port.Ledger,
	applier move.Applier,
) Moves {
	return &moves{store: store, applier: applier}
}

func (r *moves) Repair(
	ctx context.Context,
	threadID string,
) error {
	st, err := r.store.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile moves: thread %s: %w", threadID, err)
	}
	move, ok := st.PendingMove()
	if !ok || move.Phase != runner.MoveApplying {
		return nil
	}
	if err = r.applier.ApplyMove(ctx, threadID, move.RequestID, move.Note); err != nil {
		return fmt.Errorf("lifecycle: boot reconcile moves: thread %s: %w", threadID, err)
	}
	return nil
}
