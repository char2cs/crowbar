package settlement

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type BootOpSettler interface {
	Finish(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	Fail(
		ctx context.Context,
		id string,
		cause error,
	) (
		domainoperation.Operation,
		error,
	)
	Cancel(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	Reject(
		ctx context.Context,
		id string,
		cause error,
	) (
		domainoperation.Operation,
		error,
	)
}
