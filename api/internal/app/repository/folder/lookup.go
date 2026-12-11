package folder

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrUnknownFolder = store.ErrUnknownFolder
	ErrUnknownThread = store.ErrUnknownThread
	ErrNoSpace       = problem.New(problem.InvalidArgument, "folder repository: a placement with no folder and no parent thread names no space")
)

type lookup struct {
	rows store.Store
}

func (r *Repository) lookup() lookup {
	return lookup{rows: r.rows}
}

func (l lookup) ofFolder(
	ctx context.Context,
	id string,
) (
	store.Snapshot,
	error,
) {
	space, err := l.rows.SpaceOfFolder(ctx, id)
	if err != nil {
		return store.Snapshot{}, err
	}
	return l.rows.Get(ctx, space)
}

func (l lookup) ofThread(
	ctx context.Context,
	thread domain.ThreadID,
) (
	store.Snapshot,
	error,
) {
	space, err := l.rows.SpaceOfThread(ctx, thread)
	if err != nil {
		return store.Snapshot{}, err
	}
	return l.rows.Get(ctx, space)
}

func (l lookup) spaceOfPlacement(
	ctx context.Context,
	thread domain.ThreadID,
	at domainfolder.Placement,
) (
	space string,
	err error,
) {
	space, err = l.rows.SpaceOfThread(ctx, thread)
	if !errors.Is(err, store.ErrUnknownThread) {
		return space, err
	}
	if at.Folder != "" {
		return l.rows.SpaceOfFolder(ctx, at.Folder)
	}
	if at.ParentThread != "" {
		return l.rows.SpaceOfThread(ctx, at.ParentThread)
	}
	return "", ErrNoSpace
}
