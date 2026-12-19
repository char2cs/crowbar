package lease

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type LeaseKeeper struct {
	rows  store.Operations
	clock fact.Clock
}

func NewLeaseKeeper(
	rows store.Operations,
	clock fact.Clock,
) *LeaseKeeper {
	return &LeaseKeeper{rows: rows, clock: clock}
}

func (l *LeaseKeeper) Renew(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return Renew(ctx, l.rows, l.clock, id)
}

func (l *LeaseKeeper) Lapse(
	ctx context.Context,
	id string,
	reason string,
) (
	domainoperation.Operation,
	error,
) {
	return lapse.Lapse(ctx, l.rows, l.clock, id, reason)
}

func (l *LeaseKeeper) LapseAllHeld(
	ctx context.Context,
	reason string,
) error {
	return lapse.LapseAllHeld(ctx, l.rows, l.clock, reason)
}

func (l *LeaseKeeper) Expire(
	ctx context.Context,
	now time.Time,
) error {
	return Expire(ctx, l.rows, now)
}
