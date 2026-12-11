package reconcile

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type BootOpOperations interface {
	Unfinished(
		ctx context.Context,
	) (
		[]domainoperation.Operation,
		error,
	)
	Get(
		ctx context.Context,
		id string,
	) (
		*domainoperation.Operation,
		error,
	)
}
