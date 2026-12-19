package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type TerminalPlacement struct {
	places placer
}

func NewTerminalPlacement(
	repo *Repository,
	roots SpaceRoots,
) *TerminalPlacement {
	return &TerminalPlacement{places: placer{repo: repo, roots: roots}}
}

func (t *TerminalPlacement) ThreadPlace(
	ctx context.Context,
	threadID string,
) (
	spot place.Terminal,
	err error,
) {
	found, err := t.places.of(ctx, thread.ID(threadID))
	if err != nil {
		return place.Terminal{}, err
	}
	return place.Terminal{SpaceID: found.space, FolderID: found.folderID, Cwd: found.root}, nil
}

func (t *TerminalPlacement) SpaceRoot(
	ctx context.Context,
	spaceID string,
) (
	root string,
	err error,
) {
	return t.places.spaceRoot(ctx, spaceID)
}
