package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SpaceOperations interface {
	Start(
		ctx context.Context,
		spec operation.Spec,
	) (
		domainoperation.Operation,
		error,
	)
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
}
