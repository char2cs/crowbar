package operation

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type Starter interface {
	Start(
		ctx context.Context,
		spec fact.Spec,
	) (
		domainoperation.Operation,
		error,
	)
	Record(
		ctx context.Context,
		spec fact.Spec,
		cause error,
	) (
		domainoperation.Operation,
		error,
	)
}
