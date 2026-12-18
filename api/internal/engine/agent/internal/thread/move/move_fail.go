package move

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
)

func (o *Mover) FailMove(
	ctx context.Context,
	id string,
	requestID string,
	reason string,
) error {
	move, err := o.pendingMove(ctx, id, requestID)
	if err != nil {
		return err
	}
	row, err := ledger.NewRow(ledger.KindMove, "", "", closedMove(move, ledger.MoveFailed, reason))
	if err != nil {
		return fmt.Errorf("thread: fail move %s: %w", id, err)
	}
	if _, _, err := o.deps.Ledger.Append(ctx, id, row); err != nil {
		return fmt.Errorf("thread: fail move %s: %w", id, err)
	}
	return nil
}

func (o *Mover) pendingMove(
	ctx context.Context,
	id string,
	requestID string,
) (
	ledger.Move,
	error,
) {
	state, err := o.deps.Ledger.State(ctx, id)
	if err != nil {
		return ledger.Move{}, fmt.Errorf("thread: move %s: %w", id, err)
	}
	move, ok := state.PendingMove()
	if !ok || move.RequestID != requestID {
		return ledger.Move{}, fmt.Errorf("thread: move %s: request %s: %w", id, requestID, fault.ErrNoPendingMove)
	}
	return move, nil
}

func closedMove(
	move ledger.Move,
	phase string,
	reason string,
) ledger.Move {
	return ledger.Move{
		Phase:     phase,
		RequestID: move.RequestID,
		To:        move.To,
		ParentID:  move.ParentID,
		Order:     move.Order,
		Label:     move.Label,
		Reason:    reason,
	}
}
