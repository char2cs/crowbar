package folder

import (
	"context"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type IconExtensions interface {
	Catalogue() registry.Catalogue
	IconAction(
		owner domainextension.ID,
	) (
		action string,
		declared bool,
	)
	Action(
		ctx context.Context,
		id domainextension.ID,
		action string,
		origin origin.Origin,
		call extension.CallContext,
		values string,
	) (
		result runtime.ActionResult,
		err error,
	)
}
