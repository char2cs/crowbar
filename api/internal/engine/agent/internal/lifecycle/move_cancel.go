package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type MoveCancel struct {
	store port.Ledger
	touch thread.LiveSnapshots
}

func NewMoveCancel(
	store port.Ledger,
	touch thread.LiveSnapshots,
) *MoveCancel {
	return &MoveCancel{store: store, touch: touch}
}

func (c *MoveCancel) Cancel(
	ctx context.Context,
	threadID string,
	reason string,
) error {
	_, _, err := c.store.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return c.CancelPending(st, reason)
	})
	if err != nil {
		return fmt.Errorf("lifecycle: cancel move: %w", err)
	}
	c.touch.Touch(ctx, threadID)
	return nil
}

func (c *MoveCancel) CancelPending(
	st ledger.State,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	move, ok := st.PendingMove()
	if !ok || move.Phase != ledger.MoveRequested {
		return nil, nil
	}
	row, err := ledger.NewRow(ledger.KindMove, "", "", closedMove(move, ledger.MoveCancelled, reason))
	if err != nil {
		return nil, fmt.Errorf("lifecycle: cancel move: %w", err)
	}
	return []ledger.Row{row}, nil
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
