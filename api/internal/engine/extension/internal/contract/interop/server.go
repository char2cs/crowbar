package interop

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Server interface {
	Serve(
		caller model.Context,
		consumer domain.ExtensionID,
		ordinal int,
		chain scope.Chain,
	) (
		built model.Context,
		next scope.Chain,
		err error,
	)
}
