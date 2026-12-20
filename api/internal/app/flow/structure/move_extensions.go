package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type MoveExtensions interface {
	ruleOwners
	Constraints(
		ctx context.Context,
		owner extension.ID,
		folder string,
	) (
		rules []shape.ConstraintRule,
		err error,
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
