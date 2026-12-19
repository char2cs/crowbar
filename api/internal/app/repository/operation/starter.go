package operation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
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
