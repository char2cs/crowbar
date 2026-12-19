package folder

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/asynx"
	asynxModels "github.com/char2cs/asynx/models"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/writer"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	shards     = 8
	queueDepth = 1000
	allEvents  = `^folder\.`
)

func New(
	ctx context.Context,
	db *gorm.DB,
	events asynxModels.Store,
	snapshots asynxModels.SnapshotStore,
	blobs *blob.Store,
	home string,
) (
	*Repository,
	error,
) {
	rows, err := store.New(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("folder repository: %w", err)
	}
	ax, err := asynx.New[ledger.Aggregate]().
		WithEventStore(events).
		WithSnapshotStore(snapshots).
		WithShardingOpts(asynx.ShardingOpts{Shards: shards, QueueDepth: queueDepth}).
		WithSyncProjection(allEvents, store.Project).
		Build()
	if err != nil {
		return nil, fmt.Errorf("folder repository: build: %w", err)
	}
	return &Repository{Writer: writer.NewWriter(ax, rows, blobs, home), rows: rows, blobs: blobs}, nil
}

func (r *Repository) Tree(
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

func (r *Repository) Placement(
	ctx context.Context,
	space string,
	thread domainthread.ID,
) (
	at domainfolder.Placement,
	found bool,
	err error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return domainfolder.Placement{}, false, err
	}
	at, found = held.Tree.Placement(thread)
	return at, found, nil
}

func (r *Repository) Placements(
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
	return place.PlacementsOf(held.Tree, ids), nil
}

func (r *Repository) FolderByPath(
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

func (r *Repository) Folder(
	ctx context.Context,
	space string,
	id string,
) (
	found domainfolder.Folder,
	ok bool,
	err error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return domainfolder.Folder{}, false, err
	}
	found, ok = held.Tree.Folder(id)
	return found, ok, nil
}

func (r *Repository) NearestOwned(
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
	nearest, found = place.NearestOwnedFolder(held.Tree, from)
	return nearest, found, nil
}

func (r *Repository) RowsWithoutThread(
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

func (r *Repository) Allocated(
	ctx context.Context,
	space string,
	extension string,
	path string,
) (
	bool,
	error,
) {
	held, err := r.rows.Get(ctx, space)
	if err != nil {
		return false, err
	}
	return alloc.Allocated(&ledger.Aggregate{Allocations: held.Allocations}, extension, path), nil
}

func (r *Repository) IgnorePatterns(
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

func (r *Repository) Icon(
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
