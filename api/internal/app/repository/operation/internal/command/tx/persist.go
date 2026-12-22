package tx

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const RetainedSettled = 500

func Persist(
	ctx context.Context,
	tx store.Tx,
	op domainoperation.Operation,
) (
	saved domainoperation.Operation,
	err error,
) {
	saved = SettleItems(op)
	fact, err := EncodeChanged(saved)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("repository/operation: %s: %w", saved.ID, err)
	}
	if err := tx.Save(ctx, saved, fact); err != nil {
		return domainoperation.Operation{}, err
	}
	if saved.State.Open() {
		return saved, nil
	}
	if err := tx.Prune(ctx, RetainedSettled); err != nil {
		return domainoperation.Operation{}, err
	}
	return saved, nil
}

func Touched(
	op domainoperation.Operation,
	now time.Time,
) domainoperation.Operation {
	op.Version++
	op.UpdatedAt = now
	return op
}

func EncodeChanged(
	op domainoperation.Operation,
) (
	fact []byte,
	err error,
) {
	payload, err := json.Marshal(op)
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	fact, err = json.Marshal(journal.Envelope{
		ID:      uuid.NewString(),
		Name:    event.OperationChanged,
		Target:  op.ID,
		Space:   journal.SpaceUnlessEmpty(op.Space),
		Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return fact, nil
}
