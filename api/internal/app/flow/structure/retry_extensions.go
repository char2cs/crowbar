package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type RetryExtensions interface {
	On(id domain.ExtensionID) bool
	RetryAction(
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
		result runtime.ActionResult,
		err error,
	)
}
