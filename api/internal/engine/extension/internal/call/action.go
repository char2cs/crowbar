package call

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Action interface {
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
	Prepare(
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
	HeldAction(
		owner domain.ExtensionID,
		action string,
	) bool
}
