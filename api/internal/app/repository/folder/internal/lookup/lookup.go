package lookup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

var (
	ErrUnknownFolder = store.ErrUnknownFolder
	ErrUnknownThread = store.ErrUnknownThread
)

type Lookup struct {
	rows store.Store
}

func New(
	rows store.Store,
) Lookup {
	return Lookup{rows: rows}
}

func (l Lookup) OfSpace(
	ctx context.Context,
	space string,
) (
	store.Snapshot,
	error,
) {
	return l.rows.Get(ctx, space)
}

func (l Lookup) OfFolder(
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

func (l Lookup) OfThread(
	ctx context.Context,
	thread domainthread.ID,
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
