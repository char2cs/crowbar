package submit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Actions interface {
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
}
