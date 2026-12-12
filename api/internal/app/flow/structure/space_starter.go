package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SpaceStarter interface {
	Start(
		ctx context.Context,
		spec operation.Spec,
	) (
		domainoperation.Operation,
		error,
	)
}
