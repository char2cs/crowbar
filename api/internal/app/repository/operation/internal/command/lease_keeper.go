package command

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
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
		reason string,
	) (
		domainoperation.Operation,
		error,
	)
}
