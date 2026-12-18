package lease

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const TimedOut = "timed out"

func Expire(
	ctx context.Context,
	ops store.Operations,
	now time.Time,
) error {
	return lapse.LapseWhere(ctx, ops, now, TimedOut, expiredAt(now))
}

func expiredAt(
	now time.Time,
) lapse.LeaseDue {
	return func(op domainoperation.Operation) bool {
		return lapse.IsHeld(op) && op.Lease.Expired(now)
	}
}
