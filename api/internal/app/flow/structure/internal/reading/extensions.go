package reading

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type Extensions interface {
	ConstraintsByFolder(
		ctx context.Context,
		owner extension.ID,
	) (
		rules map[string][]shape.ConstraintRule,
		err error,
	)
}
