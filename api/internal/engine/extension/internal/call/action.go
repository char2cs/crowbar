package call

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Action interface {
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
	Prepare(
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
	HeldAction(
		owner extension.ID,
		action string,
	) bool
}
