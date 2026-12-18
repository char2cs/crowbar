package lease

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Renew(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	return tx.Mutate(ctx, ops, clock, id, lapse.UnlessLapsed(renewing))
}

func renewing(
	op domainoperation.Operation,
	now time.Time,
) (
	domainoperation.Operation,
	error,
) {
	if !op.State.Open() {
		return op, fmt.Errorf("operation %s: cannot renew while %s: %w", op.ID, op.State, problem.ErrConflict)
	}
	op.Lease = op.Lease.Renew(now)
	return tx.Touched(op, now), nil
}
