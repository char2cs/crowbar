package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type RenameExtensions interface {
	ruleOwners
	RenameAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
	Action(
		ctx context.Context,
		id extension.ID,
		action string,
		origin event.Origin,
		call shape.CallContext,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
}
