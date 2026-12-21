package lease

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type Keeper struct {
	rows  store.Operations
	clock fact.Clock
}

func New(
	rows store.Operations,
	clock fact.Clock,
) *Keeper {
	return &Keeper{rows: rows, clock: clock}
}

func (l *Keeper) Renew(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return Renew(ctx, l.rows, l.clock, id)
}

func (l *Keeper) Lapse(
	ctx context.Context,
	id string,
	reason string,
) (
	domainoperation.Operation,
	error,
) {
	return lapse.Lapse(ctx, l.rows, l.clock, id, reason)
}

func (l *Keeper) LapseAllHeld(
	ctx context.Context,
	reason string,
) error {
	return lapse.AllHeld(ctx, l.rows, l.clock, reason)
}

func (l *Keeper) Expire(
	ctx context.Context,
	now time.Time,
) error {
	return Expire(ctx, l.rows, now)
}

func (l *Keeper) CountExpired(
	ctx context.Context,
	now time.Time,
) (
	int,
	error,
) {
	return CountExpired(ctx, l.rows, now)
}
