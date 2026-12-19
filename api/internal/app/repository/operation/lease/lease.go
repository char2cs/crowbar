package lease

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	keeper "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lease"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/timer"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Lease interface {
	Renew(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	Lapse(
		ctx context.Context,
		id string,
		reason string,
	) (
		domainoperation.Operation,
		error,
	)
	LapseAllHeld(
		ctx context.Context,
		reason string,
	) error
}

func New(
	ctx context.Context,
	db *gorm.DB,
	clock fact.Clock,
) (
	lease Lease,
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: lease: %w", err)
	}
	return keeper.NewLeaseKeeper(rows, clock), nil
}

func StartExpiry(
	ctx context.Context,
	db *gorm.DB,
	clock interface {
		fact.Clock
		After(
			d time.Duration,
		) <-chan time.Time
	},
	report func(err error),
) (
	stop func(),
	err error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: expiry: %w", err)
	}
	timer := timer.NewLeaseTimer(keeper.NewLeaseKeeper(rows, clock), clock, report)
	if err := timer.Start(ctx); err != nil {
		return nil, fmt.Errorf("repository/operation: expiry: %w", err)
	}
	return timer.Stop, nil
}
