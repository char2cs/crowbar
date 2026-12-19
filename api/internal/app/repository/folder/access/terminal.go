package access

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/spot"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Terminal struct {
	places spot.Spot
}

func NewTerminal(
	repo *folder.Repository,
	roots spot.Roots,
) *Terminal {
	return &Terminal{places: spot.New(repo.Lookup(), roots)}
}

func (t *Terminal) ThreadPlace(
	ctx context.Context,
	threadID string,
) (
	place domainfolder.TerminalPlace,
	err error,
) {
	found, err := t.places.Of(ctx, domain.ThreadID(threadID))
	if err != nil {
		return domainfolder.TerminalPlace{}, err
	}
	return domainfolder.TerminalPlace{SpaceID: found.Space, FolderID: found.FolderID, Cwd: found.Root}, nil
}

func (t *Terminal) SpaceRoot(
	ctx context.Context,
	spaceID string,
) (
	root string,
	err error,
) {
	return t.places.SpaceRoot(ctx, spaceID)
}
