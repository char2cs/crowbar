package lapse

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	factpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func Lapse(
	ctx context.Context,
	ops store.Operations,
	clock factpkg.Clock,
	id string,
	reason string,
) (
	op domainoperation.Operation,
	err error,
) {
	now := clock.Now()
	return txpkg.InTx(ctx, ops, func(
		ctx context.Context,
		tx store.Tx,
	) (
		domainoperation.Operation,
		error,
	) {
		return lapseIn(ctx, tx, id, now, reason)
	})
}

func lapseIn(
	ctx context.Context,
	tx store.Tx,
	id string,
	now time.Time,
	reason string,
) (
	lapsed domainoperation.Operation,
	err error,
) {
	saved, err := txpkg.MutateIn(ctx, tx, id, now, lapsing(reason))
	if err != nil {
		return domainoperation.Operation{}, err
	}
	fact, err := encodeLapsed(saved)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("repository/operation: %s: %w", saved.ID, err)
	}
	if err := tx.AppendFact(ctx, fact); err != nil {
		return domainoperation.Operation{}, err
	}
	return saved, nil
}

func lapsing(
	reason string,
) txpkg.Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		return op.Lapse(now, reason)
	}
}

func encodeLapsed(
	op domainoperation.Operation,
) (
	fact []byte,
	err error,
) {
	payload, err := json.Marshal(leaseLapsedPayload{Reason: op.Lease.Reason})
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	fact, err = json.Marshal(txpkg.ChangedFact{
		ID:      uuid.NewString(),
		Name:    event.OperationLapsed,
		Target:  op.ID,
		Space:   op.Space,
		Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return fact, nil
}
