package spot_test

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Allowed map[string]bool

func (a Allowed) Allows(
	path string,
) bool {
	return a[path]
}

const Space = "space-1"

const Home = "/h"

const Extension = "git"

const RepoPath = "/src/crowbar"

const NoParent = ""

const InsideRepo = "u-in"

const Loose = "u-loose"

const RepoKey = "repo-key"

func Open(
	t *testing.T,
	roots folder.Roots,
) (
	*folder.Repository,
	*gorm.DB,
) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "folder.db")
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	blobs, err := blob.Open(filepath.Join(t.TempDir(), "blobs"))
	require.NoError(t, err)
	repo, err := folder.New(ctx, db, events, snapshots, blobs, Home, roots)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, repo.Close(ctx))
		closeStores(t, db, events, snapshots)
	})
	return repo, db
}

func closeStores(
	t *testing.T,
	db *gorm.DB,
	opened ...any,
) {
	t.Helper()
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
	for _, one := range opened {
		closeOne(t, one)
	}
}

func closeOne(
	t *testing.T,
	opened any,
) {
	t.Helper()
	closer, ok := opened.(io.Closer)
	if ok {
		require.NoError(t, closer.Close())
	}
}

func Owner(
	t *testing.T,
) domainfolder.Owner {
	t.Helper()
	parsed, err := domainfolder.ParseOwner(Extension)
	require.NoError(t, err)
	return parsed
}

func Upsert(
	t *testing.T,
	repo *folder.Repository,
	id string,
) {
	t.Helper()
	_, err := repo.Upsert(context.Background(), folder.Upsert{
		Space: Space,
		Owner: Owner(t),
		Key:   id + "-key",
		ID:    id,
		Spec:  folder.Spec{Path: RepoPath, State: domainfolder.Ready()},
		Paths: Allowed{RepoPath: true},
	})
	require.NoError(t, err)
}

func Seeded(
	t *testing.T,
	roots folder.Roots,
) (
	*folder.Repository,
	*gorm.DB,
) {
	t.Helper()
	ctx := context.Background()
	repo, db := Open(t, roots)
	Upsert(t, repo, "repo")
	_, err := repo.Create(ctx, Space, InsideRepo, "repo", "In", 0)
	require.NoError(t, err)
	_, err = repo.Create(ctx, Space, Loose, NoParent, "Loose", 1)
	require.NoError(t, err)
	require.NoError(t, repo.Place(ctx, Space, "t1", domainfolder.Placement{Folder: InsideRepo}, Idle{}))
	require.NoError(t, repo.Place(ctx, Space, "t2", domainfolder.Placement{Folder: InsideRepo, ParentThread: "t1"}, Idle{}))
	require.NoError(t, repo.Place(ctx, Space, "t3", domainfolder.Placement{Folder: Loose}, Idle{}))
	return repo, db
}

type Idle struct{}

func (Idle) IsWorking(
	_ thread.ID,
) bool {
	return false
}

const SpaceRoot = "/work"

var ErrSpaceGone = errors.New("space is gone")

type Roots map[string]string

func (f Roots) Get(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	root, found := f[id]
	if !found {
		return domainspace.Space{}, ErrSpaceGone
	}
	return domainspace.Space{ID: id, Root: root}, nil
}
