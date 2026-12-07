package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func Cancel(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	return mutate(ctx, ops, clock, id, domainoperation.Operation.Cancel)
}
