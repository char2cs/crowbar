package operation

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Starter interface {
	Start(
		ctx context.Context,
		spec Spec,
	) (
		domainoperation.Operation,
		error,
	)
	Record(
		ctx context.Context,
		spec Spec,
		cause error,
	) (
		domainoperation.Operation,
		error,
	)
}
