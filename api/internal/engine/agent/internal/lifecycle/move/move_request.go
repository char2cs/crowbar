package move

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const replacedMoveReason = "replaced by a newer move"

type Request interface {
	Request(
		ctx context.Context,
		threadID string,
		move runner.Move,
	) (
		ready bool,
		err error,
	)
}

type request struct {
	store port.Ledger
	touch progress.Snapshots
}

func NewRequest(
	store port.Ledger,
	touch progress.Snapshots,
) Request {
	return &request{store: store, touch: touch}
}

func (r *request) Request(
	ctx context.Context,
	threadID string,
	move runner.Move,
) (
	ready bool,
	err error,
) {
	move.Phase = runner.MoveRequested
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
	move runner.Move,
) (
	rows []ledger.Row,
	ready bool,
	err error,
) {
	if prior, ok := st.PendingMove(); ok && prior.RequestID != move.RequestID {
		replaced, err := ledger.NewRow(ledger.KindMove, "", "", closedMove(prior, runner.MoveCancelled, replacedMoveReason))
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
