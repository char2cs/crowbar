package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type MoveExtensions interface {
	ruleOwners
	Constraints(
		ctx context.Context,
		owner domain.ExtensionID,
		folder string,
	) (
		rules []shape.ConstraintRule,
		err error,
	)
	Action(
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
