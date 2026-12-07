package command

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func LapseAllHeld(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	reason string,
) error {
	return lapseWhere(ctx, ops, clock.Now(), reason, isHeld)
}

func lapseWhere(
	ctx context.Context,
	ops store.Operations,
	now time.Time,
	reason string,
	matches leaseDue,
) error {
	_, err := inTx(ctx, ops, func(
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
	matches leaseDue,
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

func isHeld(
	op domainoperation.Operation,
) bool {
	return op.State.Open()
}
