package structure

import (
	"context"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type MoveExtensions interface {
	ruleOwners
	Constraints(
		ctx context.Context,
		owner domainextension.ID,
		folder string,
	) (
		rules []extension.ConstraintRule,
		err error,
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
