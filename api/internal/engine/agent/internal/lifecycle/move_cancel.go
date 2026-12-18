package lifecycle

import (
	"context"
	"fmt"

	threadphase "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type MoveCancel struct {
	store port.Ledger
	touch threadphase.Snapshots
}

func NewMoveCancel(
	store port.Ledger,
	touch threadphase.Snapshots,
) *MoveCancel {
	return &MoveCancel{store: store, touch: touch}
}

func (c *MoveCancel) Cancel(
	ctx context.Context,
	threadID string,
	reason string,
) error {
	_, _, err := c.store.Do(ctx, threadID, func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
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
	st transcript.AliasLedgerState,
	reason string,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	move, ok := st.PendingMove()
	if !ok || move.Phase != transcript.LedgerMoveRequested {
		return nil, nil
	}
	row, err := transcript.LedgerNewRow(transcript.LedgerKindMove, "", "", closedMove(move, transcript.LedgerMoveCancelled, reason))
	if err != nil {
		return nil, fmt.Errorf("lifecycle: cancel move: %w", err)
	}
	return []transcript.AliasLedgerRow{row}, nil
}

func closedMove(
	move transcript.AliasLedgerMove,
	phase string,
	reason string,
) transcript.AliasLedgerMove {
	return transcript.AliasLedgerMove{
		Phase:     phase,
		RequestID: move.RequestID,
		To:        move.To,
		ParentID:  move.ParentID,
		Order:     move.Order,
		Label:     move.Label,
		Reason:    reason,
	}
}
