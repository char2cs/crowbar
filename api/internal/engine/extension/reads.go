package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (e *Extension) Tools(
	id domain.ExtensionID,
) []registry.ToolDefinition {
	return e.registry.Tools(id)
}

func (e *Extension) Catalogue() registry.Catalogue {
	return e.registry.Catalogue()
}

func (e *Extension) Decorations(
	ctx context.Context,
	spaceID string,
) (
	snapshot DecorationSnapshot,
	err error,
) {
	return e.decorations.Snapshot(ctx, spaceID)
}

func (e *Extension) Constraints(
	ctx context.Context,
	owner domain.ExtensionID,
	folder string,
) (
	rules []ConstraintRule,
	err error,
) {
	return e.constraints.Constraints(ctx, owner.String(), folder)
}
