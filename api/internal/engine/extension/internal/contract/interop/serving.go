package interop

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type serving interface {
	Serve(
		caller model.Context,
		consumer extension.ID,
		ordinal int,
		chain bound.ContextChain,
	) (
		built model.Context,
		next bound.ContextChain,
		err error,
	)
}
