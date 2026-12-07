package command

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const timedOut = "timed out"

func Expire(
	ctx context.Context,
	ops store.Operations,
	now time.Time,
) error {
	return lapseWhere(ctx, ops, now, timedOut, expiredAt(now))
}

func expiredAt(
	now time.Time,
) leaseDue {
	return func(op domainoperation.Operation) bool {
		return isHeld(op) && op.Lease.Expired(now)
	}
}
