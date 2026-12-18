package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const replacedMoveReason = "replaced by a newer move"

type MoveRequest struct {
	store port.Ledger
	touch thread.LiveSnapshots
}

func NewMoveRequest(
	store port.Ledger,
	touch thread.LiveSnapshots,
) *MoveRequest {
	return &MoveRequest{store: store, touch: touch}
}

func (r *MoveRequest) Request(
	ctx context.Context,
	threadID string,
	move ledger.Move,
) (
	ready bool,
	err error,
) {
	move.Phase = ledger.MoveRequested
	_, _, err = r.store.Do(ctx, threadID, func(
		st ledger.State,
	) (
		rows []ledger.Row,
		err error,
	) {
		rows, ready, err = requestRows(st, move)
		return rows, err
	})
	if err != nil {
		return false, fmt.Errorf("lifecycle: request move: %w", err)
	}
	r.touch.Touch(ctx, threadID)
	return ready, nil
}

func requestRows(
	st ledger.State,
	move ledger.Move,
) (
	rows []ledger.Row,
	ready bool,
	err error,
) {
	if prior, ok := st.PendingMove(); ok && prior.RequestID != move.RequestID {
		replaced, err := ledger.NewRow(ledger.KindMove, "", "", closedMove(prior, ledger.MoveCancelled, replacedMoveReason))
		if err != nil {
			return nil, false, err
		}
		rows = append(rows, replaced)
	}
	asked, err := ledger.NewRow(ledger.KindMove, "", "", move)
	if err != nil {
		return nil, false, err
	}
	next := st.Clone()
	next.Apply(asked)
	_, ready = next.MoveReady()
	return append(rows, asked), ready, nil
}
