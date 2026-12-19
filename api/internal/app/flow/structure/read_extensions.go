package structure

import (
	"context"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type ReadExtensions interface {
	ruleOwners
	Constraints(
		ctx context.Context,
		owner domainextension.ID,
		folder string,
	) (
		rules []extension.ConstraintRule,
		err error,
	)
}
