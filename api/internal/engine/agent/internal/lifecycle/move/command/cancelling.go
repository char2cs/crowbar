package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type cancelling struct {
	store ledgerport.Ledger
	touch progress.Snapshots
}

func NewCancel(
	store ledgerport.Ledger,
	touch progress.Snapshots,
) Cancel {
	return &cancelling{store: store, touch: touch}
}

func (c *cancelling) Cancel(
	ctx context.Context,
	threadID string,
	withdrawal runner.Withdrawal,
) (
	withdrawn string,
	err error,
) {
	_, _, err = c.store.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		move, ok := st.PendingMove()
		if !ok || !withdrawal.Concerns(move) {
			return nil, nil
		}
		if move.Phase == runner.MoveApplying {
			return nil, submission.ErrMoveUnderWay
		}
		withdrawn = move.RequestID
		return c.CancelPending(st, withdrawal.Reason)
	})
	if err != nil {
		return "", fmt.Errorf("lifecycle: cancel move: %w", err)
	}
	c.touch.Touch(ctx, threadID)
	return withdrawn, nil
}

func (c *cancelling) CancelPending(
	st ledger.State,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	move, ok := st.PendingMove()
	if !ok || move.Phase != runner.MoveRequested {
		return nil, nil
	}
	row, err := ledger.NewRow(ledger.KindMove, "", "", closedMove(move, runner.MoveCancelled, reason))
	if err != nil {
		return nil, fmt.Errorf("lifecycle: cancel move: %w", err)
	}
	return []ledger.Row{row}, nil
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
