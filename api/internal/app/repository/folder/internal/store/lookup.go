package store

import (
	"context"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Lookup struct {
	rows Store
}

func NewLookup(
	rows Store,
) Lookup {
	return Lookup{rows: rows}
}

func (l Lookup) OfSpace(
	ctx context.Context,
	space string,
) (
	Snapshot,
	error,
) {
	return l.rows.Get(ctx, space)
}

func (l Lookup) OfFolder(
	ctx context.Context,
	id string,
) (
	Snapshot,
	error,
) {
	space, err := l.rows.SpaceOfFolder(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	return l.rows.Get(ctx, space)
}

func (l Lookup) FolderOfThread(
	ctx context.Context,
	thread domainthread.ID,
) (
	string,
	error,
) {
	return l.rows.FolderOfThread(ctx, thread)
}

func (l Lookup) OfThread(
	ctx context.Context,
	thread domainthread.ID,
) (
	Snapshot,
	error,
) {
	space, err := l.rows.SpaceOfThread(ctx, thread)
	if err != nil {
		return Snapshot{}, err
	}
	return l.rows.Get(ctx, space)
}
