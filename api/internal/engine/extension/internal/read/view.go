package read

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type View interface {
	Catalogue() registry.Catalogue
	Decorations(
		ctx context.Context,
		spaceID string,
	) (
		snapshot stored.Snapshot,
		err error,
	)
	Constraints(
		ctx context.Context,
		owner extension.ID,
		folder string,
	) (
		rules []constraint.Rule,
		err error,
	)
	ConstraintsByFolder(
		ctx context.Context,
		owner extension.ID,
	) (
		rules map[string][]constraint.Rule,
		err error,
	)
}
