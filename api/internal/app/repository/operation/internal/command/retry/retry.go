package retry

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func BeginAttempt(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
) (
	key idempotency.Key,
	err error,
) {
	now := clock.Now()
	op, err := txpkg.InTx(ctx, ops, func(
		ctx context.Context,
		tx store.Tx,
	) (
		domainoperation.Operation,
		error,
	) {
		return beginIn(ctx, tx, id, now)
	})
	if err != nil {
		return "", err
	}
	return op.AttemptKey(), nil
}

func beginIn(
	ctx context.Context,
	tx store.Tx,
	id string,
	now time.Time,
) (
	op domainoperation.Operation,
	err error,
) {
	found, err := tx.Find(ctx, id)
	if err != nil {
		return domainoperation.Operation{}, err
	}
	if found == nil {
		return domainoperation.Operation{}, problem.New(problem.NotFound, "no operation "+id)
	}
	if found.State == domainoperation.Running {
		return *found, nil
	}
	next, err := advance(*found, now)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("repository/operation: attempt: %w", err)
	}
	return txpkg.Persist(ctx, tx, next)
}

func advance(
	op domainoperation.Operation,
	now time.Time,
) (
	next domainoperation.Operation,
	err error,
) {
	if op.State == domainoperation.Accepted {
		return op.Start(now)
	}
	return op.Retry(now)
}
