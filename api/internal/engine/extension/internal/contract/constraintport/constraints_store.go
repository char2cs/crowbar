package constraintport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

type ConstraintsStore interface {
	Set(
		ctx context.Context,
		extension string,
		folder string,
		rules []constraint.Rule,
	) error
	Clear(
		ctx context.Context,
		extension string,
		folder string,
	) error
}
