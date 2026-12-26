package lease

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const TimedOut = "timed out"

func expire(
	ctx context.Context,
	ops store.Operations,
	now time.Time,
	held holding,
) error {
	if err := renewHeld(ctx, ops, now, held); err != nil {
		return err
	}
	return lapse.Where(ctx, ops, now, TimedOut, func(op domainoperation.Operation) bool {
		return expiredOpen(op, now) && !held(op.ID)
	})
}

func renewHeld(
	ctx context.Context,
	ops store.Operations,
	now time.Time,
	held holding,
) error {
	_, err := tx.InTx(ctx, ops, func(
		ctx context.Context,
		rows store.Tx,
	) (
		domainoperation.Operation,
		error,
	) {
		return domainoperation.Operation{}, renewMatching(ctx, rows, now, held)
	})
	return err
}

func renewMatching(
	ctx context.Context,
	rows store.Tx,
	now time.Time,
	held holding,
) error {
	all, err := rows.All(ctx)
	if err != nil {
		return err
	}
	for _, op := range all {
		if !expiredOpen(op, now) || !held(op.ID) {
			continue
		}
		if _, err := tx.MutateIn(ctx, rows, op.ID, now, renewing()); err != nil {
			return err
		}
	}
	return nil
}

func expiredOpen(
	op domainoperation.Operation,
	now time.Time,
) bool {
	return lapse.IsOpen(op) && op.Lease.Expired(now)
}
