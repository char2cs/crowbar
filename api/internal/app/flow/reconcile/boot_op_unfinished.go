package reconcile

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type BootOpUnfinished interface {
	Unfinished(
		ctx context.Context,
	) (
		[]domainoperation.Operation,
		error,
	)
}
