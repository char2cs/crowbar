package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Cancelled(
	ctx context.Context,
	ops store.Operations,
	id string,
) (
	cancelled bool,
	err error,
) {
	found, err := ops.ByID(ctx, id)
	if err != nil {
		return false, err
	}
	if found == nil {
		return false, problem.New(problem.NotFound, "no operation "+id)
	}
	return found.State == domainoperation.Cancelled, nil
}
