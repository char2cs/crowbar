package relocation

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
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
	if _, err = m.withdraw(ctx, held.Tree, thread.ID(id), reason); err != nil {
		return fmt.Errorf("structure: cancel move of thread %s: %w", id, err)
	}
	return nil
}

func (m *treeMover) withdraw(
	ctx context.Context,
	layout tree.Tree,
	id thread.ID,
	reason string,
) (
	withdrawn string,
	err error,
) {
	withdrawn, err = m.threads.CancelMove(ctx, id.String(), ledgermove.Withdrawal{Reason: reason})
	if err != nil || withdrawn == "" {
		return "", err
	}
	order := ledgermove.Withdrawal{RequestID: withdrawn, Reason: reason}
	return withdrawn, m.cancelCompanions(ctx, layout.Companions(id), order)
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
