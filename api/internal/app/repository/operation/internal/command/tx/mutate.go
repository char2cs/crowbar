package tx

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Mutate(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
	apply Change,
) (
	updated domainoperation.Operation,
	err error,
) {
	now := clock.Now()
	return InTx(ctx, ops, func(
		ctx context.Context,
		tx store.Tx,
	) (
		domainoperation.Operation,
		error,
	) {
		return MutateIn(ctx, tx, id, now, apply)
	})
}

func MutateIn(
	ctx context.Context,
	tx store.Tx,
	id string,
	now time.Time,
	apply Change,
) (
	updated domainoperation.Operation,
	err error,
) {
	found, err := tx.Find(ctx, id)
	if err != nil {
		return domainoperation.Operation{}, err
	}
	if found == nil {
		return domainoperation.Operation{}, problem.New(problem.NotFound, "no operation "+id)
	}
	changed, err := apply(*found, now)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("repository/operation: %w", err)
	}
	return Persist(ctx, tx, changed)
}

func InTx(
	ctx context.Context,
	ops store.Operations,
	run Run,
) (
	result domainoperation.Operation,
	err error,
) {
	detached := context.WithoutCancel(ctx)
	err = ops.Atomically(detached, func(tx store.Tx) (runErr error) {
		result, runErr = run(detached, tx)
		return runErr
	})
	return result, err
}
