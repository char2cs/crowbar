package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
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
		result wit.ActionResult,
		err error,
	)
}
