package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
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
	id domain.ExtensionID,
) (
	domain.BootOpStanding,
	error,
) {
	held, err := o.registry.standingOf(ctx, id)
	if err != nil {
		return domain.BootOpStanding{}, err
	}
	return domain.BootOpStanding{Name: held.name, On: held.on, Approved: held.approved}, nil
}
