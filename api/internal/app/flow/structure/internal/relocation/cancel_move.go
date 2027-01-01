package relocation

import (
	"context"
	"errors"
	"fmt"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (m *treeMover) CancelMove(
	ctx context.Context,
	id string,
	reason string,
) error {
	record, err := m.records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("structure: cancel move of thread %s: %w", id, err)
	}
	held, err := m.folders.Tree(ctx, record.SpaceID)
	if err != nil {
		return fmt.Errorf("structure: cancel move of thread %s: tree: %w", id, err)
	}
	withdrawn, err := m.threads.CancelMove(ctx, id, ledgermove.Withdrawal{Reason: reason})
	if err != nil {
		return fmt.Errorf("structure: cancel move of thread %s: %w", id, err)
	}
	if withdrawn == "" {
		return nil
	}
	return m.cancelCompanions(ctx, held.Tree.Companions(thread.ID(id)), ledgermove.Withdrawal{RequestID: withdrawn, Reason: reason})
}

func (m *treeMover) cancelCompanions(
	ctx context.Context,
	companions []thread.ID,
	order ledgermove.Withdrawal,
) (
	err error,
) {
	for _, companion := range companions {
		_, failed := m.threads.CancelMove(ctx, companion.String(), ledgermove.Withdrawal{
			RequestID: companionRequest(order.RequestID, companion),
			Reason:    order.Reason,
		})
		err = errors.Join(err, failed)
	}
	if err != nil {
		return fmt.Errorf("structure: cancel the moves that follow: %w", err)
	}
	return nil
}

func companionRequest(
	requestID string,
	companion thread.ID,
) string {
	return requestID + "-" + companion.String()
}
