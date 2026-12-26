package lapse

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	factpkg "github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Lapse(
	ctx context.Context,
	ops store.Operations,
	clock factpkg.Clock,
	id string,
	failure problem.Problem,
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
		return lapseIn(ctx, tx, id, now, failure)
	})
}

func lapseIn(
	ctx context.Context,
	tx store.Tx,
	id string,
	now time.Time,
	failure problem.Problem,
) (
	lapsed domainoperation.Operation,
	err error,
) {
	saved, err := txpkg.MutateIn(ctx, tx, id, now, lapsing(failure))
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
	failure problem.Problem,
) txpkg.Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		return op.Lapse(now, failure)
	}
}

func encodeLapsed(
	op domainoperation.Operation,
) (
	fact []byte,
	err error,
) {
	payload, err := json.Marshal(lapsedPayload{Reason: op.Error.Message})
	if err != nil {
		return nil, fmt.Errorf("encode payload: %w", err)
	}
	fact, err = json.Marshal(journal.Envelope{
		ID:      uuid.NewString(),
		Name:    event.OperationLapsed,
		Target:  op.ID,
		Space:   journal.SpaceUnlessEmpty(op.Space),
		Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("encode fact: %w", err)
	}
	return fact, nil
}
