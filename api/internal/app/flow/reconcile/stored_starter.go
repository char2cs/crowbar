package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type StoredStarter interface {
	Start(
		ctx context.Context,
		spec fact.Spec,
	) (
		domainoperation.Operation,
		error,
	)
}
