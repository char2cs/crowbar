package icon

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type IconExtensions interface {
	Catalogue() registry.Catalogue
	IconAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
	Action(
		ctx context.Context,
		id extension.ID,
		action string,
		origin origin.Origin,
		call shape.CallContext,
		values string,
	) (
		result wittypes.ActionResult,
		err error,
	)
}
