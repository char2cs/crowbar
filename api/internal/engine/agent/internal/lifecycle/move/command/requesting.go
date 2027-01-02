package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

const replacedMoveReason = "replaced by a newer move"

type requesting struct {
	store ledgerport.Ledger
	touch progress.Snapshots
	owed  func(ctx context.Context, threadID string) bool
	later func(ctx context.Context, threadID string)
}

func NewRequest(
	store ledgerport.Ledger,
	touch progress.Snapshots,
	owed func(ctx context.Context, threadID string) bool,
	later func(ctx context.Context, threadID string),
) Request {
	return &requesting{store: store, touch: touch, owed: owed, later: later}
}

func (r *requesting) Request(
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
	needsOthersFirst := move.Prepare != "" || r.owed(ctx, threadID)
	if ready && needsOthersFirst {
		r.later(ctx, threadID)
		return false, nil
	}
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
