package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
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
		id domain.ExtensionID,
		action string,
		origin domain.Origin,
		call contract.ContextCall,
		values string,
	) (
		result runtime.ActionResult,
		err error,
	)
	Slot(
		ctx context.Context,
		id domain.ExtensionID,
		surface string,
		calls []contract.ContextCall,
	) (
		items [][]runtime.SlotItem,
		err error,
	)
}
