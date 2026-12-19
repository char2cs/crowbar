package lapse

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	txpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func LapseAllHeld(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	reason string,
) error {
	return LapseWhere(ctx, ops, clock.Now(), reason, IsHeld)
}

func LapseWhere(
	ctx context.Context,
	ops store.Operations,
	now time.Time,
	reason string,
	matches LeaseDue,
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
	matches LeaseDue,
) error {
	all, err := tx.All(ctx)
	if err != nil {
		return err
	}
	for _, op := range all {
		if !matches(op) {
			continue
		}
		if _, err := lapseIn(ctx, tx, op.ID, now, reason); err != nil {
			return err
		}
	}
	return nil
}

func IsHeld(
	op domainoperation.Operation,
) bool {
	return op.State.Open()
}
