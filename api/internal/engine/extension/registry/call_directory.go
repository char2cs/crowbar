package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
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
	id extension.ID,
) (
	extension.ExtcallStanding,
	error,
) {
	held, err := d.registry.standingOf(ctx, id)
	if err != nil {
		return extension.ExtcallStanding{}, err
	}
	return extension.ExtcallStanding{
		Name:        held.name,
		Description: held.description,
		Enabled:     held.on,
		Granted:     held.approved,
	}, nil
}
