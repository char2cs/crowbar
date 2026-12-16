package command

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func CountExpired(
	ctx context.Context,
	ops store.Operations,
	now time.Time,
) (
	count int,
	err error,
) {
	all, err := ops.All(ctx)
	if err != nil {
		return 0, err
	}
	for _, op := range all {
		if holdsExpiredLease(op, now) {
			count++
		}
	}
	return count, nil
}

func holdsExpiredLease(
	op domainoperation.Operation,
	now time.Time,
) bool {
	leased := isHeld(op) || op.State == domainoperation.Lapsed
	return leased && op.Lease.Expired(now)
}
