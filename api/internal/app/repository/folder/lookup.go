package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

var (
	ErrUnknownFolder = store.ErrUnknownFolder
	ErrUnknownThread = store.ErrUnknownThread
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
	thread thread.ID,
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
