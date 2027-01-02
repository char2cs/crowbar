package query

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Reads struct {
	rows  store.Store
	blobs blob.Store
}

func New(
	rows store.Store,
	blobs blob.Store,
) *Reads {
	return &Reads{rows: rows, blobs: blobs}
}

func (r *Reads) Tree(
	ctx context.Context,
	space string,
) (
	Snapshot,
	error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Tree: held.Tree, Rev: held.Rev, Offset: held.Offset}, nil
}

func (r *Reads) Above(
	ctx context.Context,
	space string,
	id string,
) (
	tree.Tree,
	error,
) {
	return r.rows.Above(ctx, space, id)
}

func (r *Reads) Placement(
	ctx context.Context,
	space string,
	thread domainthread.ID,
) (
	at domainfolder.Placement,
	found bool,
	err error,
) {
	return r.rows.PlacementOf(ctx, space, thread)
}

func (r *Reads) Placements(
	ctx context.Context,
	space string,
	ids []domainthread.ID,
) (
	map[domainthread.ID]domainfolder.Placement,
	error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return nil, err
	}
	return place.ByThread(held.Tree, ids), nil
}

func (r *Reads) FolderByPath(
	ctx context.Context,
	space string,
	path string,
) (
	found domainfolder.Folder,
	ok bool,
	err error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return domainfolder.Folder{}, false, err
	}
	found, ok = place.FolderByPath(held.Tree, path)
	return found, ok, nil
}

func (r *Reads) Folder(
	ctx context.Context,
	space string,
	id string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	return r.rows.FolderByID(ctx, space, id)
}

func (r *Reads) PlacedFolder(
	ctx context.Context,
	thread domainthread.ID,
) (
	id string,
	placed bool,
	err error,
) {
	id, err = r.rows.FolderOfThread(ctx, thread)
	if errors.Is(err, store.ErrUnknownThread) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return id, true, nil
}

func (r *Reads) IgnorePatternsOf(
	ctx context.Context,
	folderID string,
) (
	[]string,
	error,
) {
	return r.rows.IgnorePatternsOf(ctx, folderID)
}

func (r *Reads) NearestOwned(
	ctx context.Context,
	space string,
	from string,
) (
	nearest domainfolder.Folder,
	found bool,
	err error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return domainfolder.Folder{}, false, err
	}
	nearest, found = held.Tree.NearestOwned(from)
	return nearest, found, nil
}

func (r *Reads) RowsWithoutThread(
	ctx context.Context,
	space string,
	known []domainthread.ID,
) (
	[]domainthread.ID,
	error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return nil, err
	}
	return place.RowsWithoutThread(held.Tree, known), nil
}

func (r *Reads) Allocated(
	ctx context.Context,
	space string,
	extension string,
	path string,
) (
	bool,
	error,
) {
	return r.rows.IsAllocated(ctx, space, extension, path)
}

func (r *Reads) IgnorePatterns(
	ctx context.Context,
	space string,
) (
	map[string][]string,
	error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return nil, err
	}
	return held.Ignore, nil
}

func (r *Reads) Icon(
	ctx context.Context,
	space string,
	id string,
) (
	image []byte,
	err error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("folder: icon %s: %w", id, err)
	}
	stored, found := held.Tree.Folder(id)
	if !found {
		return nil, fmt.Errorf("folder: icon %s: %w", id, problem.ErrNotFound)
	}
	digest, hasImage := record.ImageDigest(stored.Style.Icon)
	if !hasImage {
		return nil, fmt.Errorf("folder: icon %s: no image: %w", id, problem.ErrNotFound)
	}
	image, err = r.blobs.Get(blob.RefPrefix + digest)
	if errors.Is(err, blob.ErrNotFound) {
		return nil, fmt.Errorf("folder: icon %s: %w", id, problem.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("folder: icon %s: %w", id, err)
	}
	return image, nil
}
