package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ProcessRoots struct {
	owner       domain.ExtensionID
	allocations ProcessAllocations
}

func NewProcessRoots(
	owner domain.ExtensionID,
	allocations ProcessAllocations,
) *ProcessRoots {
	return &ProcessRoots{owner: owner, allocations: allocations}
}

func (r *ProcessRoots) Scope(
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
