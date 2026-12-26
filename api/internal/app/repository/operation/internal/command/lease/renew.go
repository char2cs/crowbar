package lease

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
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
	return tx.Mutate(ctx, ops, clock, id, lapse.UnlessLapsed(renewing()))
}

func renewing() tx.Change {
	return tx.WhileOpen("renew", unchanged)
}

func unchanged(
	op domainoperation.Operation,
) domainoperation.Operation {
	return op
}
