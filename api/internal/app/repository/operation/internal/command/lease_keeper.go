package command

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type leaseKeeper interface {
	Hold(
		id string,
	) (
		release func(),
	)
	Lapse(
		ctx context.Context,
		id string,
		failure problem.Problem,
	) (
		domainoperation.Operation,
		error,
	)
}
