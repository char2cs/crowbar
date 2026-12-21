package move

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Cancel interface {
	Cancel(
		ctx context.Context,
		threadID string,
		reason string,
	) error

	CancelPending(
		st ledger.State,
		reason string,
	) (
		[]ledger.Row,
		error,
	)
}

type cancel struct {
	store port.Ledger
	touch progress.Snapshots
}

func NewCancel(
	store port.Ledger,
	touch progress.Snapshots,
) Cancel {
	return &cancel{store: store, touch: touch}
}

func (c *cancel) Cancel(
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

func (c *cancel) CancelPending(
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
