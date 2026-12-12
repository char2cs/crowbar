package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CallDirectory struct {
	registry *Registry
}

func NewCallDirectory(
	registry *Registry,
) *CallDirectory {
	return &CallDirectory{registry: registry}
}

func (d *CallDirectory) Standing(
	ctx context.Context,
	id domain.ExtensionID,
) (
	domain.ExtcallStanding,
	error,
) {
	held, err := d.registry.standingOf(ctx, id)
	if err != nil {
		return domain.ExtcallStanding{}, err
	}
	return domain.ExtcallStanding{
		Name:        held.name,
		Description: held.description,
		Enabled:     held.on,
		Granted:     held.approved,
	}, nil
}
