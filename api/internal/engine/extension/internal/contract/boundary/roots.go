package boundary

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Roots interface {
	Scope(
		ctx context.Context,
		call model.Context,
	) (
		scope broker.Scope,
		err error,
	)
}
type roots struct {
	owner       domain.ExtensionID
	allocations Allocations
}

func New(
	owner domain.ExtensionID,
	allocations Allocations,
) Roots {
	return &roots{owner: owner, allocations: allocations}
}

func (r *roots) Scope(
	ctx context.Context,
	call model.Context,
) (
	scope broker.Scope,
	err error,
) {
	allocated, err := r.allocations.Allocated(ctx, r.owner, call.SpaceID)
	if err != nil {
		return broker.Scope{}, fmt.Errorf("contract: allocated paths of %s in %s: %w", r.owner, call.SpaceID, err)
	}
	return broker.Scope{Space: call.SpaceRoot, Allocated: allocated}, nil
}
