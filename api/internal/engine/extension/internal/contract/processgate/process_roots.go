package processgate

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
)

type ProcessRoots struct {
	owner       extension.ID
	allocations ProcessAllocations
}

func NewProcessRoots(
	owner extension.ID,
	allocations ProcessAllocations,
) *ProcessRoots {
	return &ProcessRoots{owner: owner, allocations: allocations}
}

func (r *ProcessRoots) Scope(
	ctx context.Context,
	call model.Context,
) (
	scope tree.Scope,
	err error,
) {
	allocated, err := r.allocations.Allocated(ctx, r.owner, call.SpaceID)
	if err != nil {
		return tree.Scope{}, fmt.Errorf("contract: allocated paths of %s in %s: %w", r.owner, call.SpaceID, err)
	}
	return tree.Scope{Space: call.SpaceRoot, Allocated: allocated}, nil
}
