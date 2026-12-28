package dismiss

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Reject(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
	cause error,
) (
	op domainoperation.Operation,
	err error,
) {
	return tx.Mutate(ctx, ops, clock, id, rejecting(problem.Of(cause)))
}

func rejecting(
	reason problem.Problem,
) tx.Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		return op.Reject(now, reason)
	}
}
