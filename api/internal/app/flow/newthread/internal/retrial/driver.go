package retrial

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Driver interface {
	Drive(
		ctx context.Context,
		in input.Retry,
		op domainoperation.Operation,
		req request.Request,
	) (
		folder string,
		err error,
	)
}
