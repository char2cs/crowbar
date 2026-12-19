package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type BootOwners struct {
	registry *Registry
}

func NewBootOwners(
	registry *Registry,
) *BootOwners {
	return &BootOwners{registry: registry}
}

func (o *BootOwners) Standing(
	ctx context.Context,
	id extension.ID,
) (
	extension.BootOpStanding,
	error,
) {
	held, err := o.registry.standingOf(ctx, id)
	if err != nil {
		return extension.BootOpStanding{}, err
	}
	return extension.BootOpStanding{Name: held.name, On: held.on, Approved: held.approved}, nil
}
