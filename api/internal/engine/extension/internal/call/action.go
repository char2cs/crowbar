package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
)

type Action interface {
	Action(
		ctx context.Context,
		id extension.ID,
		action string,
		origin event.Origin,
		call contract.ContextCall,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
	Prepare(
		ctx context.Context,
		id extension.ID,
		action string,
		origin event.Origin,
		call contract.ContextCall,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
	HeldAction(
		owner extension.ID,
		action string,
	) bool
}
