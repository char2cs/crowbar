package folder

import "context"

type PlacementFolders struct {
	places placer
}

func NewPlacementFolders(
	roots SpaceRoots,
) *PlacementFolders {
	return &PlacementFolders{places: placer{roots: roots}}
}

func (p *PlacementFolders) Root(
	ctx context.Context,
	spaceID string,
) (
	root string,
	err error,
) {
	return p.places.spaceRoot(ctx, spaceID)
}
