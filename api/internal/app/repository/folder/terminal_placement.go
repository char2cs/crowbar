package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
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
	place domainfolder.TerminalPlace,
	err error,
) {
	found, err := t.places.of(ctx, domain.ThreadID(threadID))
	if err != nil {
		return domainfolder.TerminalPlace{}, err
	}
	return domainfolder.TerminalPlace{SpaceID: found.space, FolderID: found.folderID, Cwd: found.root}, nil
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
