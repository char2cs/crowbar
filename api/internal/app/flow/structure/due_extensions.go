package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type DueExtensions interface {
	Prepare(
		ctx context.Context,
		id domain.ExtensionID,
		action string,
		origin domain.Origin,
		call shape.CallContext,
		values string,
	) (
		result runtime.ActionResult,
		err error,
	)
}
