package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type ReadExtensions interface {
	Catalogue() registry.Catalogue
	Constraints(
		ctx context.Context,
		owner domain.ExtensionID,
		folder string,
	) (
		rules []extension.ConstraintRule,
		err error,
	)
}
