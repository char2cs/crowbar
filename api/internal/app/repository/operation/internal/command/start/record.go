package start

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Record(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	spec fact.Spec,
	cause error,
) (
	op domainoperation.Operation,
	err error,
) {
	id, err := operationID(spec.ID)
	if err != nil {
		return domainoperation.Operation{}, err
	}
	now := clock.Now()
	return txpkg.InTx(ctx, ops, func(
		ctx context.Context,
		tx store.Tx,
	) (
		domainoperation.Operation,
		error,
	) {
		return record(ctx, tx, now, id, spec, cause)
	})
}

func record(
	ctx context.Context,
	tx store.Tx,
	now time.Time,
	id string,
	spec fact.Spec,
	cause error,
) (
	op domainoperation.Operation,
	err error,
) {
	found, err := tx.Find(ctx, id)
	if err != nil {
		return domainoperation.Operation{}, err
	}
	if found != nil {
		return known(*found, spec)
	}
	failed, err := created(id, spec, now).Fail(now, problem.Of(cause))
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("repository/operation: record: %w", err)
	}
	return txpkg.Persist(ctx, tx, failed)
}
