package repair

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type moving struct {
	store   ledger.Ledger
	applier Applier
}

func NewMoves(
	store ledger.Ledger,
	applier Applier,
) Moves {
	return &moving{store: store, applier: applier}
}

func (r *moving) Repair(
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
	err = r.applier.ApplyMove(ctx, threadID, move.RequestID, move.Note)
	if problem.Refused(err) {
		slog.WarnContext(ctx, "lifecycle: closed a move that can no longer be carried out", "thread", threadID, "move", move.RequestID, "err", err)
		reason, _ := problem.Said(err)
		err = r.applier.FailMove(ctx, threadID, move.RequestID, reason)
	}
	if err != nil {
		return fmt.Errorf("lifecycle: boot reconcile moves: thread %s: %w", threadID, err)
	}
	return nil
}
