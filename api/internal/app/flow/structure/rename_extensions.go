package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type RenameExtensions interface {
	ruleOwners
	RenameAction(
		owner domain.ExtensionID,
	) (
		action string,
		declared bool,
	)
	Action(
		ctx context.Context,
		id domain.ExtensionID,
		action string,
		origin domain.Origin,
		call extension.CallContext,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
}
