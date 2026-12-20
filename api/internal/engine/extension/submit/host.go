package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

type Host interface {
	CallIn(
		ctx context.Context,
		spaceID string,
	) (
		call contract.ContextCall,
		err error,
	)
	Action(
		ctx context.Context,
		id extension.ID,
		action string,
		origin origin.Origin,
		call contract.ContextCall,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
	Slot(
		ctx context.Context,
		id extension.ID,
		surface string,
		calls []contract.ContextCall,
	) (
		items [][]wittypes.SlotItem,
		err error,
	)
}
