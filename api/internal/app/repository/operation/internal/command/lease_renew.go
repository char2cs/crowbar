package command

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Renew(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	return mutate(ctx, ops, clock, id, unlessLapsed(renewing))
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
	return touched(op, now), nil
}
