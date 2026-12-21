package surface

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Scoping interface {
	Action(
		call scope.ContextCall,
		origin origin.Origin,
	) (
		built model.Context,
	)
	Event(
		call scope.ContextCall,
		name string,
	) (
		built model.Context,
		err error,
	)
	Slot(
		call scope.ContextCall,
	) (
		built model.Context,
		err error,
	)
}
