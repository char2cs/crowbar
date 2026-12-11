package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SubmitOperations interface {
	Store(
		ctx context.Context,
		id string,
		intent operation.Intent,
	) error
	Progress(
		ctx context.Context,
		id string,
		item domainoperation.Item,
	) (
		domainoperation.Operation,
		error,
	)
}
