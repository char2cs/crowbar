package mover

import (
	"context"
	"fmt"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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
	row, err := modelledger.NewRow(modelledger.KindMove, "", "", closedMove(move, ledger.MoveFailed, reason))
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
	runner.Move,
	error,
) {
	state, err := o.deps.Ledger.State(ctx, id)
	if err != nil {
		return runner.Move{}, fmt.Errorf("thread: move %s: %w", id, err)
	}
	move, ok := state.PendingMove()
	if !ok || move.RequestID != requestID {
		return runner.Move{}, fmt.Errorf("thread: move %s: request %s: %w", id, requestID, record.ErrNoPendingMove)
	}
	return move, nil
}

func closedMove(
	move runner.Move,
	phase string,
	reason string,
) runner.Move {
	return runner.Move{
		Phase:     phase,
		RequestID: move.RequestID,
		To:        move.To,
		ParentID:  move.ParentID,
		Order:     move.Order,
		Label:     move.Label,
		Reason:    reason,
	}
}
