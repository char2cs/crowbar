package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type ReadExtensions interface {
	ruleOwners
	Constraints(
		ctx context.Context,
		owner domain.ExtensionID,
		folder string,
	) (
		rules []extension.ConstraintRule,
		err error,
	)
}
