package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
)

type Roots struct {
	places spot.Spot
}

func NewRoots(
	roots spot.Roots,
) *Roots {
	return &Roots{places: spot.New(lookup.Lookup{}, roots)}
}

func (p *Roots) Root(
	ctx context.Context,
	spaceID string,
) (
	root string,
	err error,
) {
	return p.places.SpaceRoot(ctx, spaceID)
}
