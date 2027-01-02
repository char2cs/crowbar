package port

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type DeleteSettler interface {
	Finish(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	Refuse(
		ctx context.Context,
		id string,
		cause error,
	) (
		domainoperation.Operation,
		error,
	)
}
