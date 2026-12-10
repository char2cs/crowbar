package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type CreateOperations interface {
	Start(
		ctx context.Context,
		spec operation.Spec,
	) (
		domainoperation.Operation,
		error,
	)
	Store(
		ctx context.Context,
		id string,
		intent operation.Intent,
	) error
	Finish(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
}
