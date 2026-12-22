package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type MoveExtensions interface {
	Constraints(
		ctx context.Context,
		owner extension.ID,
		folder string,
	) (
		rules []shape.ConstraintRule,
		err error,
	)
}
