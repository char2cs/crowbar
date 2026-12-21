package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Host interface {
	CallIn(
		ctx context.Context,
		spaceID string,
	) (
		call scope.ContextCall,
		err error,
	)
	Action(
		ctx context.Context,
		id extension.ID,
		action string,
		origin origin.Origin,
		call scope.ContextCall,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
	Slot(
		ctx context.Context,
		id extension.ID,
		surface string,
		calls []scope.ContextCall,
	) (
		items [][]wittypes.SlotItem,
		err error,
	)
}
