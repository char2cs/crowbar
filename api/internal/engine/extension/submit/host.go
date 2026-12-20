package submit

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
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
		result runtime.ActionResult,
		err error,
	)
	Slot(
		ctx context.Context,
		id extension.ID,
		surface string,
		calls []contract.ContextCall,
	) (
		items [][]runtime.SlotItem,
		err error,
	)
}
