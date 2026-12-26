package lapse

import (
	"context"
	"time"

	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func AllOpen(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	reason string,
) error {
	return Where(ctx, ops, clock.Now(), reason, IsOpen)
}

func Where(
	ctx context.Context,
	ops store.Operations,
	now time.Time,
	reason string,
	matches Due,
) error {
	_, err := txpkg.InTx(ctx, ops, func(
		ctx context.Context,
		tx store.Tx,
	) (
		domainoperation.Operation,
		error,
	) {
		return domainoperation.Operation{}, lapseMatching(ctx, tx, now, reason, matches)
	})
	return err
}

func lapseMatching(
	ctx context.Context,
	tx store.Tx,
	now time.Time,
	reason string,
	matches Due,
) error {
	failure := problem.Problem{Code: problem.Timeout, Message: reason}
	all, err := tx.All(ctx)
	if err != nil {
		return err
	}
	for _, op := range all {
		if !matches(op) {
			continue
		}
		if _, err := lapseIn(ctx, tx, op.ID, now, failure); err != nil {
			return err
		}
	}
	return nil
}

func IsOpen(
	op domainoperation.Operation,
) bool {
	return op.State.Open()
}
