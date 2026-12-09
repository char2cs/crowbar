package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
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
	move transcript.AliasLedgerMove,
) (
	ready bool,
	err error,
) {
	move.Phase = transcript.LedgerMoveRequested
	_, _, err = r.store.Do(ctx, threadID, func(
		st transcript.AliasLedgerState,
	) (
		rows []transcript.AliasLedgerRow,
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
	st transcript.AliasLedgerState,
	move transcript.AliasLedgerMove,
) (
	rows []transcript.AliasLedgerRow,
	ready bool,
	err error,
) {
	if prior, ok := st.PendingMove(); ok && prior.RequestID != move.RequestID {
		replaced, err := transcript.LedgerNewRow(transcript.LedgerKindMove, "", "", closedMove(prior, transcript.LedgerMoveCancelled, replacedMoveReason))
		if err != nil {
			return nil, false, err
		}
		rows = append(rows, replaced)
	}
	asked, err := transcript.LedgerNewRow(transcript.LedgerKindMove, "", "", move)
	if err != nil {
		return nil, false, err
	}
	next := st.Clone()
	next.Apply(asked)
	_, ready = next.MoveReady()
	return append(rows, asked), ready, nil
}
