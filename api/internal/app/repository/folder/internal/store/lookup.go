package store

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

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

func (l Lookup) FoldersOfThreads(
	ctx context.Context,
	space string,
) (
	map[domainthread.ID]string,
	error,
) {
	return l.rows.FoldersOfThreads(ctx, space)
}

func (l Lookup) PathsOf(
	ctx context.Context,
	space string,
	extension string,
) (
	[]string,
	error,
) {
	return l.rows.AllocatedPaths(ctx, space, extension)
}

func (l Lookup) FoldersOf(
	ctx context.Context,
	space string,
) (
	tree.Tree,
	error,
) {
	return l.rows.FolderTree(ctx, space)
}

func (l Lookup) FolderByID(
	ctx context.Context,
	space string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	return l.rows.FolderByID(ctx, space, id)
}

func (l Lookup) OwnedFolder(
	ctx context.Context,
	space string,
	owner folder.Owner,
	key folder.Key,
) (
	folder.Folder,
	bool,
	error,
) {
	return l.rows.OwnedFolder(ctx, space, owner, key)
}

func (l Lookup) PlacedIn(
	ctx context.Context,
	space string,
	folderID string,
) (
	[]domainthread.ID,
	error,
) {
	return l.rows.PlacedIn(ctx, space, folderID)
}

func (l Lookup) IgnorePatternsOf(
	ctx context.Context,
	folderID string,
) (
	[]string,
	error,
) {
	return l.rows.IgnorePatternsOf(ctx, folderID)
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
